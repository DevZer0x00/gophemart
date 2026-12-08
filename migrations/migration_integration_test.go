//go:build integration

package migrations_test

import (
	"gophemart/internal/helper"
	"gophemart/migrations"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunMigrations(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)

	err := migrations.RunMigrations(db)
	require.NoError(t, err)
}
