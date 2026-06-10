// Package config loads WAL demo settings from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds connection strings and logical replication identifiers.
//
// The demo runs two Postgres instances:
//   - source: holds the real `orders` table, wal_level=logical.
//   - target: holds a duplicate `orders` table the consumer keeps in sync.
//
// Three connection strings are involved:
//   - SourceDSN     — ordinary SQL on the source (producer writes; consumer
//     creates the publication/slot and drops the slot).
//   - SourceReplDSN — replication connection on the source (replication=database);
//     the consumer streams WAL over it.
//   - TargetDSN     — ordinary SQL on the target; the consumer applies the
//     decoded INSERT/UPDATE/DELETE here.
type Config struct {
	SourceDSN      string // source: normal SQL connection
	SourceReplDSN  string // source: replication connection (replication=database)
	TargetDSN      string // target: normal SQL connection (apply destination)
	Slot           string // logical replication slot name (on source)
	Publication    string // publication name (on source)
	DropSlotOnExit bool   // consumer drops the slot on graceful shutdown
}

// Load reads config from the environment, applying defaults for the
// non-connection fields. SourceDSN is always required; the consumer
// additionally needs SourceReplDSN and TargetDSN (see RequireConsumer).
func Load() (Config, error) {
	c := Config{
		SourceDSN:      os.Getenv("PG_SOURCE_DSN"),
		SourceReplDSN:  os.Getenv("PG_SOURCE_REPL_DSN"),
		TargetDSN:      os.Getenv("PG_TARGET_DSN"),
		Slot:           envOr("PG_SLOT", "wal_demo_slot"),
		Publication:    envOr("PG_PUBLICATION", "wal_demo_pub"),
		DropSlotOnExit: envBool("PG_DROP_SLOT_ON_EXIT", true),
	}
	if c.SourceDSN == "" {
		return c, fmt.Errorf("PG_SOURCE_DSN is required")
	}
	return c, nil
}

// RequireConsumer validates the fields only the consumer needs.
func (c Config) RequireConsumer() error {
	if c.SourceReplDSN == "" {
		return fmt.Errorf("PG_SOURCE_REPL_DSN is required")
	}
	if c.TargetDSN == "" {
		return fmt.Errorf("PG_TARGET_DSN is required")
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
