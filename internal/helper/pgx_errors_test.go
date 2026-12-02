package helper

import (
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func TestIsDuplicateError(t *testing.T) {
	assert.False(t, IsDuplicateError(sql.ErrNoRows))
	assert.False(t, IsDuplicateError(sql.ErrTxDone))
	assert.True(t, IsDuplicateError(&pgconn.PgError{
		Code: "23505",
	}))
}

func TestIsNoRows(t *testing.T) {
	assert.True(t, IsNoRows(sql.ErrNoRows))
}
