package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pglogrepl"
	"github.com/jackc/pgx/v5/pgxpool"
)

// applier decodes pgoutput logical-replication messages and replays the
// resulting row changes onto the target database. It caches RelationMessages
// (the column layout sent once per table) so later INSERT/UPDATE/DELETE
// messages — which carry only data, not column names — can be turned back into
// SQL keyed by the table's replica identity (here, the primary key).
type applier struct {
	pool      *pgxpool.Pool
	relations map[uint32]*pglogrepl.RelationMessage
}

func newApplier(pool *pgxpool.Pool) *applier {
	return &applier{pool: pool, relations: map[uint32]*pglogrepl.RelationMessage{}}
}

// apply parses one XLogData payload and dispatches it.
func (a *applier) apply(ctx context.Context, walData []byte) error {
	msg, err := pglogrepl.Parse(walData)
	if err != nil {
		return fmt.Errorf("parse logical msg: %w", err)
	}
	switch m := msg.(type) {
	case *pglogrepl.RelationMessage:
		a.relations[m.RelationID] = m
	case *pglogrepl.InsertMessage:
		return a.applyInsert(ctx, m)
	case *pglogrepl.UpdateMessage:
		return a.applyUpdate(ctx, m)
	case *pglogrepl.DeleteMessage:
		return a.applyDelete(ctx, m)
	default:
		// Begin/Commit/Type/Origin/Truncate — nothing to mirror.
	}
	return nil
}

func (a *applier) applyInsert(ctx context.Context, m *pglogrepl.InsertMessage) error {
	rel, ok := a.relations[m.RelationID]
	if !ok {
		return fmt.Errorf("insert for unknown relation %d", m.RelationID)
	}
	cols, vals := columns(rel, m.Tuple)

	ph := placeholders(len(vals))
	setList := upsertAssignments(rel, cols)
	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO UPDATE SET %s",
		tableName(rel), strings.Join(quoteAll(cols), ", "), strings.Join(ph, ", "),
		strings.Join(quoteAll(keyNames(rel)), ", "), setList)

	if _, err := a.pool.Exec(ctx, sql, vals...); err != nil {
		return fmt.Errorf("insert into %s: %w", rel.RelationName, err)
	}
	logRow("INSERT", rel, m.Tuple)
	return nil
}

func (a *applier) applyUpdate(ctx context.Context, m *pglogrepl.UpdateMessage) error {
	rel, ok := a.relations[m.RelationID]
	if !ok {
		return fmt.Errorf("update for unknown relation %d", m.RelationID)
	}
	// Key comes from the old tuple if the key columns changed (OldTuple set),
	// otherwise the unchanged key is in the new tuple.
	keyTuple := m.NewTuple
	if m.OldTuple != nil {
		keyTuple = m.OldTuple
	}
	keyCols, keyVals := keyColumns(rel, keyTuple)
	if len(keyCols) == 0 {
		return fmt.Errorf("update on %s has no replica-identity key", rel.RelationName)
	}

	// SET every non-key column that actually carries a value (skip 'u' =
	// unchanged TOAST, which pgoutput omits).
	var setCols []string
	var setVals []any
	for i, c := range rel.Columns {
		if isKey(c) {
			continue
		}
		v, present := value(m.NewTuple.Columns[i])
		if !present {
			continue
		}
		setCols = append(setCols, c.Name)
		setVals = append(setVals, v)
	}
	if len(setCols) == 0 {
		return nil // only key present and unchanged; nothing to do
	}

	args := append(setVals, keyVals...)
	sql := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		tableName(rel), clause(setCols, 0, ", "), clause(keyCols, len(setCols), " AND "))

	if _, err := a.pool.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("update %s: %w", rel.RelationName, err)
	}
	logRow("UPDATE", rel, keyTuple)
	return nil
}

func (a *applier) applyDelete(ctx context.Context, m *pglogrepl.DeleteMessage) error {
	rel, ok := a.relations[m.RelationID]
	if !ok {
		return fmt.Errorf("delete for unknown relation %d", m.RelationID)
	}
	if m.OldTuple == nil {
		return fmt.Errorf("delete on %s carried no key tuple (REPLICA IDENTITY?)", rel.RelationName)
	}
	keyCols, keyVals := keyColumns(rel, m.OldTuple)
	if len(keyCols) == 0 {
		return fmt.Errorf("delete on %s has no replica-identity key", rel.RelationName)
	}
	sql := fmt.Sprintf("DELETE FROM %s WHERE %s", tableName(rel), clause(keyCols, 0, " AND "))
	if _, err := a.pool.Exec(ctx, sql, keyVals...); err != nil {
		return fmt.Errorf("delete %s: %w", rel.RelationName, err)
	}
	logRow("DELETE", rel, m.OldTuple)
	return nil
}

// --- tuple/relation helpers ---

// columns returns the present (non-unchanged) column names and values of a
// tuple, aligned to the relation's column order.
func columns(rel *pglogrepl.RelationMessage, t *pglogrepl.TupleData) ([]string, []any) {
	var cols []string
	var vals []any
	for i, c := range rel.Columns {
		v, present := value(t.Columns[i])
		if !present {
			continue
		}
		cols = append(cols, c.Name)
		vals = append(vals, v)
	}
	return cols, vals
}

func keyColumns(rel *pglogrepl.RelationMessage, t *pglogrepl.TupleData) ([]string, []any) {
	var cols []string
	var vals []any
	for i, c := range rel.Columns {
		if !isKey(c) {
			continue
		}
		v, _ := value(t.Columns[i])
		cols = append(cols, c.Name)
		vals = append(vals, v)
	}
	return cols, vals
}

// value converts one pgoutput tuple column to a Go value. The bool is false for
// an unchanged TOAST value ('u'), which must be skipped entirely.
func value(c *pglogrepl.TupleDataColumn) (any, bool) {
	switch c.DataType {
	case 'n': // null
		return nil, true
	case 'u': // unchanged TOAST — value not sent
		return nil, false
	case 'b': // binary
		return c.Data, true
	default: // 't' text (the normal case for proto_version 1)
		return string(c.Data), true
	}
}

func isKey(c *pglogrepl.RelationMessageColumn) bool { return c.Flags&1 != 0 }

func keyNames(rel *pglogrepl.RelationMessage) []string {
	var names []string
	for _, c := range rel.Columns {
		if isKey(c) {
			names = append(names, c.Name)
		}
	}
	return names
}

func tableName(rel *pglogrepl.RelationMessage) string {
	return quoteIdent(rel.Namespace) + "." + quoteIdent(rel.RelationName)
}

// --- SQL string builders ---

// placeholders returns ["$1","$2",...] of length n.
func placeholders(n int) []string {
	ph := make([]string, n)
	for i := range ph {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	return ph
}

// clause renders `col = $k` pairs joined by sep, with placeholders starting at
// offset+1. Use ", " for SET lists and " AND " for WHERE lists.
func clause(cols []string, offset int, sep string) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		parts[i] = fmt.Sprintf("%s = $%d", quoteIdent(c), offset+i+1)
	}
	return strings.Join(parts, sep)
}

// upsertAssignments builds the `col = EXCLUDED.col` list for the non-key columns
// of an INSERT ... ON CONFLICT DO UPDATE, making re-applies idempotent.
func upsertAssignments(rel *pglogrepl.RelationMessage, insertCols []string) string {
	keys := map[string]bool{}
	for _, k := range keyNames(rel) {
		keys[k] = true
	}
	var parts []string
	for _, c := range insertCols {
		if keys[c] {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s = EXCLUDED.%s", quoteIdent(c), quoteIdent(c)))
	}
	if len(parts) == 0 {
		// Key-only table: nothing to update on conflict.
		return strings.Join(quoteAll(keyNames(rel)), ", ") + " = " + strings.Join(quoteAll(keyNames(rel)), ", ")
	}
	return strings.Join(parts, ", ")
}

func quoteAll(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = quoteIdent(c)
	}
	return out
}

func logRow(op string, rel *pglogrepl.RelationMessage, keyTuple *pglogrepl.TupleData) {
	kc, kv := keyColumns(rel, keyTuple)
	var b strings.Builder
	fmt.Fprintf(&b, "applied %s %s", op, rel.RelationName)
	for i := range kc {
		fmt.Fprintf(&b, " %s=%v", kc[i], kv[i])
	}
	log.Print(b.String())
}
