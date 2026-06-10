// Command producer drives a real `orders` table on the source database with a
// continuous stream of INSERT / UPDATE / DELETE statements. Every change lands
// in the source WAL, where the consumer decodes it and mirrors it onto the
// target database. Run it and watch `make show` / `make diff` track along.
package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aktis/postgres-wal-demo/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tick is how often the producer makes one random change.
const tick = 2 * time.Second

var statuses = []string{"pending", "paid", "shipped", "cancelled"}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := pgxpool.New(ctx, cfg.SourceDSN)
	if err != nil {
		log.Fatalf("connect source: %v", err)
	}
	defer pool.Close()

	if err := initSchema(ctx, pool); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	log.Printf("producing random insert/update/delete on source every %s (ctrl-c to stop)", tick)

	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		if err := step(ctx, pool); err != nil {
			if ctx.Err() != nil {
				break // shutting down
			}
			log.Printf("step: %v", err)
		}
		select {
		case <-ctx.Done():
			log.Printf("shutdown complete")
			return
		case <-ticker.C:
		}
	}
	log.Printf("shutdown complete")
}

// step performs one random change. UPDATE/DELETE fall back to INSERT when the
// table is empty so the demo always makes forward progress.
func step(ctx context.Context, pool *pgxpool.Pool) error {
	switch n := rand.Intn(10); {
	case n < 5: // 50% insert
		return doInsert(ctx, pool)
	case n < 8: // 30% update
		return doUpdate(ctx, pool)
	default: // 20% delete
		return doDelete(ctx, pool)
	}
}

func doInsert(ctx context.Context, pool *pgxpool.Pool) error {
	const dml = `INSERT INTO orders (total_cents, status) VALUES ($1, $2) RETURNING id`
	amount := rand.Intn(9900) + 100
	status := statuses[rand.Intn(len(statuses))]
	var id int64
	if err := pool.QueryRow(ctx, dml, amount, status).Scan(&id); err != nil {
		return err
	}
	log.Printf("INSERT id=%d total_cents=%d status=%s", id, amount, status)
	return nil
}

func doUpdate(ctx context.Context, pool *pgxpool.Pool) error {
	id, err := randomID(ctx, pool)
	if errors.Is(err, pgx.ErrNoRows) {
		return doInsert(ctx, pool)
	}
	if err != nil {
		return err
	}
	const dml = `UPDATE orders SET total_cents = $1, status = $2 WHERE id = $3`
	amount := rand.Intn(9900) + 100
	status := statuses[rand.Intn(len(statuses))]
	if _, err := pool.Exec(ctx, dml, amount, status, id); err != nil {
		return err
	}
	log.Printf("UPDATE id=%d total_cents=%d status=%s", id, amount, status)
	return nil
}

func doDelete(ctx context.Context, pool *pgxpool.Pool) error {
	id, err := randomID(ctx, pool)
	if errors.Is(err, pgx.ErrNoRows) {
		return doInsert(ctx, pool)
	}
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM orders WHERE id = $1`, id); err != nil {
		return err
	}
	log.Printf("DELETE id=%d", id)
	return nil
}

func randomID(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, `SELECT id FROM orders ORDER BY random() LIMIT 1`).Scan(&id)
	return id, err
}

func initSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const ddl = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		total_cents INTEGER NOT NULL,
		status TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`
	_, err := pool.Exec(ctx, ddl)
	if err != nil {
		return err
	}
	// Default REPLICA IDENTITY (the primary key) is enough for the consumer to
	// key UPDATE/DELETE by id; stated explicitly here for clarity.
	_, err = pool.Exec(ctx, "ALTER TABLE orders REPLICA IDENTITY DEFAULT")
	return err
}
