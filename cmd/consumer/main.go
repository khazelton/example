// Command consumer ensures the publication + logical slot exist, then streams
// logical replication and prints custom WAL messages matching the prefix.
// On SIGINT/SIGTERM it shuts down cleanly and (by default) drops the slot so
// abandoned WAL is not retained.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/aktis/postgres-wal-demo/internal/config"
	"github.com/jackc/pglogrepl"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	adminPool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		log.Fatalf("connect admin pool: %v", err)
	}
	defer adminPool.Close()

	if err := ensurePublication(ctx, adminPool, cfg.Publication); err != nil {
		log.Fatalf("ensure publication: %v", err)
	}
	if err := ensureSlot(ctx, adminPool, cfg.Slot); err != nil {
		log.Fatalf("ensure replication slot: %v", err)
	}

	replConn, err := pgconn.Connect(ctx, cfg.ReplDSN)
	if err != nil {
		log.Fatalf("connect replication stream: %v", err)
	}

	streamErr := stream(ctx, replConn, cfg)

	// Cleanup runs with a fresh context: the signal context is already
	// canceled, but we still need to close the stream and drop the slot.
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Close the replication connection first — the slot stays "active" while a
	// walsender holds it, so dropping it would fail until this releases.
	if err := replConn.Close(cleanupCtx); err != nil {
		log.Printf("close replication conn: %v", err)
	}
	if cfg.DropSlotOnExit {
		if err := dropSlot(cleanupCtx, adminPool, cfg.Slot); err != nil {
			log.Printf("drop slot: %v", err)
		} else {
			log.Printf("dropped replication slot %s", cfg.Slot)
		}
	}

	// A stream error that is NOT just our own shutdown is fatal.
	if streamErr != nil && ctx.Err() == nil {
		log.Fatalf("stream: %v", streamErr)
	}
	log.Printf("shutdown complete")
}

// stream runs the replication receive loop until ctx is canceled or an
// unrecoverable error occurs. A clean shutdown via ctx returns nil.
func stream(ctx context.Context, replConn *pgconn.PgConn, cfg config.Config) error {
	sysident, err := pglogrepl.IdentifySystem(ctx, replConn)
	if err != nil {
		return fmt.Errorf("identify system: %w", err)
	}
	clientLSN := sysident.XLogPos
	log.Printf("connected to system %s timeline %d start LSN %s", sysident.SystemID, sysident.Timeline, sysident.XLogPos)

	pluginArgs := []string{
		"proto_version '1'",
		fmt.Sprintf("publication_names '%s'", cfg.Publication),
		"messages 'true'",
	}
	if err := pglogrepl.StartReplication(ctx, replConn, cfg.Slot, sysident.XLogPos, pglogrepl.StartReplicationOptions{PluginArgs: pluginArgs}); err != nil {
		return fmt.Errorf("start replication: %w", err)
	}
	log.Printf("listening on slot %s for prefix %q (ctrl-c to stop)", cfg.Slot, cfg.Prefix)

	standbyTimeout := 10 * time.Second
	nextStatus := time.Now().Add(standbyTimeout)

	for {
		if ctx.Err() != nil {
			return nil // graceful shutdown
		}

		if time.Now().After(nextStatus) {
			status := pglogrepl.StandbyStatusUpdate{WALWritePosition: clientLSN, WALFlushPosition: clientLSN, WALApplyPosition: clientLSN}
			if err := pglogrepl.SendStandbyStatusUpdate(ctx, replConn, status); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return fmt.Errorf("send standby status: %w", err)
			}
			nextStatus = time.Now().Add(standbyTimeout)
		}

		deadlineCtx, cancel := context.WithDeadline(ctx, nextStatus)
		rawMsg, err := replConn.ReceiveMessage(deadlineCtx)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return nil // signal canceled the receive
			}
			if pgconn.Timeout(err) {
				continue // status-update deadline, not a failure
			}
			return fmt.Errorf("receive replication message: %w", err)
		}

		switch msg := rawMsg.(type) {
		case *pgproto3.ErrorResponse:
			return fmt.Errorf("wal error: %+v", msg)
		case *pgproto3.CopyData:
			if len(msg.Data) == 0 {
				continue
			}
			switch msg.Data[0] {
			case pglogrepl.PrimaryKeepaliveMessageByteID:
				pkm, err := pglogrepl.ParsePrimaryKeepaliveMessage(msg.Data[1:])
				if err != nil {
					log.Printf("parse keepalive: %v", err)
					continue
				}
				if pkm.ReplyRequested {
					nextStatus = time.Time{} // force immediate status reply
				}
				if pkm.ServerWALEnd > clientLSN {
					clientLSN = pkm.ServerWALEnd
				}
			case pglogrepl.XLogDataByteID:
				xld, err := pglogrepl.ParseXLogData(msg.Data[1:])
				if err != nil {
					log.Printf("parse xlog: %v", err)
					continue
				}
				handleXLog(&xld, cfg.Prefix)
				clientLSN = xld.WALStart
			default:
				log.Printf("unknown copydata message %x", msg.Data[0])
			}
		default:
			log.Printf("unexpected message: %T", rawMsg)
		}
	}
}

func ensurePublication(ctx context.Context, pool *pgxpool.Pool, publication string) error {
	ddl := fmt.Sprintf("CREATE PUBLICATION %s FOR ALL TABLES", quoteIdent(publication))
	_, err := pool.Exec(ctx, ddl)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "42710" { // duplicate_object
			return nil
		}
	}
	return err
}

func ensureSlot(ctx context.Context, pool *pgxpool.Pool, slot string) error {
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_replication_slots WHERE slot_name = $1)", slot).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	var created, lsn string
	if err := pool.QueryRow(ctx, "SELECT slot_name, lsn FROM pg_create_logical_replication_slot($1, 'pgoutput')", slot).Scan(&created, &lsn); err != nil {
		return err
	}
	log.Printf("created replication slot %s at LSN %s", created, lsn)
	return nil
}

// dropSlot removes the slot, retrying while a just-closed walsender still holds
// it (Postgres releases the slot asynchronously after the conn drops).
func dropSlot(ctx context.Context, pool *pgxpool.Pool, slot string) error {
	var lastErr error
	for attempt := 0; attempt < 10; attempt++ {
		_, err := pool.Exec(ctx, "SELECT pg_drop_replication_slot($1)", slot)
		if err == nil {
			return nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "55006" { // object_in_use
			lastErr = err
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(250 * time.Millisecond):
			}
			continue
		}
		return err
	}
	return lastErr
}

func handleXLog(xld *pglogrepl.XLogData, prefix string) {
	logicalMsg, err := pglogrepl.Parse(xld.WALData)
	if err != nil {
		log.Printf("parse logical msg: %v", err)
		return
	}
	msg, ok := logicalMsg.(*pglogrepl.LogicalDecodingMessage)
	if !ok || msg.Prefix != prefix {
		return
	}
	var payload map[string]any
	if err := json.Unmarshal(msg.Content, &payload); err != nil {
		log.Printf("decode payload: %v raw=%q", err, string(msg.Content))
		return
	}
	log.Printf("received logical message lsn=%s payload=%v", xld.WALStart, payload)
}

func quoteIdent(id string) string {
	return "\"" + strings.ReplaceAll(id, "\"", "\"\"") + "\""
}
