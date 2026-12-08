//go:build integration

package repository

import (
	"database/sql"
	"gophemart/internal/helper"
	"gophemart/internal/model"
	"io"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getUserRepo(t *testing.T, db *sql.DB) *UserRepository {
	logger := zerolog.New(io.Discard)

	return NewUserRepository(
		db,
		&logger,
		helper.NewRetryableHelper(
			&helper.StandardSleeper{},
			func(err error) bool {
				return false
			},
			[]time.Duration{},
			&logger,
		),
	)
}

func TestUserRepositoryCreateNew(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getUserRepo(t, db)

	savedUser, err := repo.CreateNew(t.Context(), &model.User{
		Username:     "test",
		PasswordHash: "password",
		CreatedAt:    time.Time{},
	})
	require.NoError(t, err)
	require.NotNil(t, savedUser)
	assert.NotNil(t, savedUser.ID)

	var has bool
	res := db.QueryRowContext(t.Context(), "SELECT 1 FROM users WHERE id = $1", savedUser.ID)
	err = res.Scan(&has)
	require.NoError(t, err)
	assert.True(t, has)

	user, err := repo.CreateNew(t.Context(), &model.User{
		Username:     "test",
		PasswordHash: "password",
		CreatedAt:    time.Time{},
	})
	assert.ErrorIs(t, ErrUserAlreadyExists, err)
	assert.Nil(t, user.ID)
}

func TestUserRepositoryFind(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getUserRepo(t, db)

	_, err := repo.CreateNew(t.Context(), &model.User{
		Username:     "test",
		PasswordHash: "password",
		CreatedAt:    time.Time{},
	})
	require.NoError(t, err)

	user, err := repo.FindByCredential(t.Context(), "test", "password")
	require.NoError(t, err)
	require.NotNil(t, user)

	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "test", user.Username)
	assert.Equal(t, "password", user.PasswordHash)
	assert.NotEmpty(t, user.CreatedAt)

	user, err = repo.FindByID(t.Context(), *user.ID)
	require.NoError(t, err)
	require.NotNil(t, user)

	assert.Equal(t, "test", user.Username)

	_, err = repo.FindByCredential(t.Context(), "test", "password1")
	assert.ErrorIs(t, ErrUserNotFound, err)
}

func TestUserRepositoryIncreaseBalanceTx(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getUserRepo(t, db)

	tx, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	savedUser, err := repo.CreateNew(t.Context(), &model.User{
		Username:     "test",
		PasswordHash: "password",
		CreatedAt:    time.Time{},
	})
	require.NoError(t, err)

	assert.Equal(t, model.Money(0), savedUser.Balance)

	err = repo.IncreaseBalanceTx(t.Context(), tx, *savedUser.ID, 10.1)
	require.NoError(t, err)

	user, err := repo.FindByIDLock(t.Context(), tx, *savedUser.ID)
	require.NoError(t, err)

	assert.Equal(t, model.Money(10.1), user.Balance)
}

func TestUserRepositoryWithdrawBalance(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getUserRepo(t, db)

	tx, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	savedUser, err := repo.CreateNew(t.Context(), &model.User{
		Username:     "test",
		PasswordHash: "password",
		CreatedAt:    time.Time{},
	})
	require.NoError(t, err)

	err = repo.IncreaseBalanceTx(t.Context(), tx, *savedUser.ID, 10.1)
	require.NoError(t, err)

	err = repo.WithdrawBalanceTx(t.Context(), tx, *savedUser.ID, 5)
	require.NoError(t, err)

	user, err := repo.FindByIDLock(t.Context(), tx, *savedUser.ID)
	require.NoError(t, err)

	assert.Equal(t, model.Money(5.1), user.Balance)
	assert.Equal(t, model.Money(5), user.Withdrawn)
}
