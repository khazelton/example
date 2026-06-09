// Package config loads WAL demo settings from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds connection strings and logical replication identifiers shared by
// the producer and consumer.
type Config struct {
	DSN            string // normal SQL connection
	ReplDSN        string // replication connection (replication=database)
	Prefix         string // logical message prefix
	Slot           string // replication slot name
	Publication    string // publication name
	DropSlotOnExit bool   // consumer drops the slot on graceful shutdown
}

// Load reads config from the environment, applying defaults for the
// non-connection fields. The two DSNs are required.
func Load() (Config, error) {
	c := Config{
		DSN:            os.Getenv("PG_DSN"),
		ReplDSN:        os.Getenv("PG_REPL_DSN"),
		Prefix:         envOr("PG_MESSAGE_PREFIX", "wal_demo"),
		Slot:           envOr("PG_SLOT", "wal_demo_slot"),
		Publication:    envOr("PG_PUBLICATION", "wal_demo_pub"),
		DropSlotOnExit: envBool("PG_DROP_SLOT_ON_EXIT", true),
	}
	if c.DSN == "" {
		return c, fmt.Errorf("PG_DSN is required")
	}
	if c.ReplDSN == "" {
		return c, fmt.Errorf("PG_REPL_DSN is required")
	}
	return c, nil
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
