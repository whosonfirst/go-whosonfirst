package tables

import (
	"database/sql"
	"sync"
)

// stmtCache holds the statements prepared for the most recent transaction passed to its prepare method,
// so that indexing many records in one transaction compiles each query once. The zero value is ready to use.
type stmtCache struct {
	mu    sync.Mutex
	tx    *sql.Tx
	stmts map[string]*sql.Stmt
}

// prepare returns the statement for 'q' in 'tx', preparing it if necessary. The statement is shared, so
// callers must not close it: committing or rolling back 'tx' does that.
func (c *stmtCache) prepare(tx *sql.Tx, q string) (*sql.Stmt, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	// Statements belong to a single transaction so start again for a new one
	if c.tx != tx {
		c.tx = tx
		c.stmts = make(map[string]*sql.Stmt)
	}

	stmt, exists := c.stmts[q]

	if exists {
		return stmt, nil
	}

	stmt, err := tx.Prepare(q)

	if err != nil {
		return nil, err
	}

	c.stmts[q] = stmt
	return stmt, nil
}
