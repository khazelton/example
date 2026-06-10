// Command consumer keeps a duplicate `orders` table on the target database in
// sync with the source. It ensures a publication + logical slot on the source,
// streams the source WAL over a replication connection, decodes the pgoutput
// INSERT/UPDATE/DELETE messages, and applies each one to the target by primary
// key. On SIGINT/SIGTERM it shuts down cleanly and (by default) drops the slot
// so abandoned WAL is not retained.
package main

import (
	"context"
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
	if err := cfg.RequireConsumer(); err != nil {
		log.Fatalf("config: %v", err)
	}

	// Source admin pool: creates the publication/slot and drops the slot.
	srcPool, err := pgxpool.New(ctx, cfg.SourceDSN)
	if err != nil {
		log.Fatalf("connect source admin pool: %v", err)
	}
	defer srcPool.Close()

	// Target pool: where decoded changes are applied.
	dstPool, err := pgxpool.New(ctx, cfg.TargetDSN)
	if err != nil {
		log.Fatalf("connect target pool: %v", err)
	}
	defer dstPool.Close()

	if err := ensureTargetSchema(ctx, dstPool); err != nil {
		log.Fatalf("ensure target schema: %v", err)
	}
	if err := ensurePublication(ctx, srcPool, cfg.Publication); err != nil {
		log.Fatalf("ensure publication: %v", err)
	}
	if err := ensureSlot(ctx, srcPool, cfg.Slot); err != nil {
		log.Fatalf("ensure replication slot: %v", err)
	}

	replConn, err := pgconn.Connect(ctx, cfg.SourceReplDSN)
	if err != nil {
		log.Fatalf("connect replication stream: %v", err)
	}

	app := newApplier(dstPool)
	streamErr := stream(ctx, replConn, app, cfg)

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
		if err := dropSlot(cleanupCtx, srcPool, cfg.Slot); err != nil {
			log.Printf("drop slot: %v", err)
		} else {
			log.Printf("dropped replication slot %s", cfg.Slot)
		}
	}

	if streamErr != nil && ctx.Err() == nil {
		log.Fatalf("stream: %v", streamErr)
	}
	log.Printf("shutdown complete")
}

// stream runs the replication receive loop until ctx is canceled or an
// unrecoverable error occurs. A clean shutdown via ctx returns nil.
func stream(ctx context.Context, replConn *pgconn.PgConn, app *applier, cfg config.Config) error {
	sysident, err := pglogrepl.IdentifySystem(ctx, replConn)
	if err != nil {
		return fmt.Errorf("identify system: %w", err)
	}
	clientLSN := sysident.XLogPos
	log.Printf("connected to source system %s timeline %d start LSN %s", sysident.SystemID, sysident.Timeline, sysident.XLogPos)

	pluginArgs := []string{
		"proto_version '1'",
		fmt.Sprintf("publication_names '%s'", cfg.Publication),
	}
	if err := pglogrepl.StartReplication(ctx, replConn, cfg.Slot, sysident.XLogPos, pglogrepl.StartReplicationOptions{PluginArgs: pluginArgs}); err != nil {
		return fmt.Errorf("start replication: %w", err)
	}
	log.Printf("streaming slot %s -> applying to target (ctrl-c to stop)", cfg.Slot)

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
				if err := app.apply(ctx, xld.WALData); err != nil && ctx.Err() == nil {
					log.Printf("apply: %v", err)
				}
				clientLSN = xld.WALStart
			default:
				log.Printf("unknown copydata message %x", msg.Data[0])
			}
		default:
			log.Printf("unexpected message: %T", rawMsg)
		}
	}
}

func ensureTargetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	// Same shape as the source table, but `id` is a plain BIGINT — the value is
	// supplied by replication, not generated here.
	const ddl = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGINT PRIMARY KEY,
		total_cents INTEGER NOT NULL,
		status TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`
	_, err := pool.Exec(ctx, ddl)
	return err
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

func quoteIdent(id string) string {
	return "\"" + strings.ReplaceAll(id, "\"", "\"\"") + "\""
}
