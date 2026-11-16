package helper

import (
	"database/sql"
	"gophemart/migrations"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

func OpenAndPrepareDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		t.Skip("DATABASE_URI environment variable not set")
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	require.NoError(t, db.PingContext(t.Context()))

	require.NoError(t, migrations.RunMigrations(db))

	_, err = db.Exec("TRUNCATE TABLE orders, order_withdraw, users")
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	return db
}
