package repository

import (
	"context"
	"database/sql"
	"sync"
)

// stmtCache is a *sql.DB that runs parameterized queries on prepared statements
// kept by query text, which saves parsing and binding the SQL on every call.
// Queries without parameters carry their values in the text, so each is run once and not kept.
type stmtCache struct {
	*sql.DB
	stmts   sync.Map   // query text -> *sql.Stmt
	prepare sync.Mutex // serializes preparing a statement not yet in stmts
}

// stmt returns the prepared statement for query, preparing it on first use.
// It returns nil when query has no parameters or fails to prepare.
// The caller then runs it on sql.DB, which reports the failure.
// Statements stay open until the database closes.
func (c *stmtCache) stmt(ctx context.Context, query string, args []any) *sql.Stmt {
	if len(args) == 0 {
		return nil
	}
	if st, ok := c.stmts.Load(query); ok {
		return st.(*sql.Stmt)
	}
	c.prepare.Lock()
	defer c.prepare.Unlock()
	if st, ok := c.stmts.Load(query); ok {
		return st.(*sql.Stmt)
	}
	st, err := c.PrepareContext(ctx, query) //nolint:sqlclosecheck // kept in stmts
	if err != nil {
		return nil
	}
	c.stmts.Store(query, st)
	return st
}

// QueryContext runs query like sql.DB.QueryContext.
func (c *stmtCache) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if st := c.stmt(ctx, query, args); st != nil { //nolint:sqlclosecheck // kept in stmts
		return st.QueryContext(ctx, args...)
	}
	return c.DB.QueryContext(ctx, query, args...)
}

// QueryRowContext runs query like sql.DB.QueryRowContext.
func (c *stmtCache) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if st := c.stmt(ctx, query, args); st != nil { //nolint:sqlclosecheck // kept in stmts
		return st.QueryRowContext(ctx, args...)
	}
	return c.DB.QueryRowContext(ctx, query, args...)
}
