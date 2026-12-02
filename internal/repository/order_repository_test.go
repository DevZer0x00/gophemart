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

func getOrderRepo(t *testing.T, db *sql.DB) *OrderRepository {
	logger := zerolog.New(io.Discard)

	return NewOrderRepository(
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

func TestOrderRepositoryCreateNew(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now()), (2, 'test1', 'test', now())",
	)
	require.NoError(t, err)

	order, err := repo.CreateNew(t.Context(), 1, "test")
	require.NoError(t, err)

	require.NotEmpty(t, order)
	assert.Equal(t, model.StatusNew, order.Status)

	_, err = repo.CreateNew(t.Context(), 2, "test")
	assert.ErrorIs(t, ErrOrderAlreadyExists, err)
}

func TestOrderRepositoryFindByNumber(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now())",
	)
	require.NoError(t, err)

	_, err = repo.CreateNew(t.Context(), 1, "test")
	require.NoError(t, err)

	order, err := repo.FindByNumber(t.Context(), "test")
	require.NoError(t, err)

	assert.NotEmpty(t, order)
	assert.Equal(t, uint64(1), order.UserID)
	assert.Equal(t, model.StatusNew, order.Status)
}

func TestOrderRepositoryFindByUser(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now()), (2, 'test1', 'test', now())",
	)
	require.NoError(t, err)

	_, err = db.ExecContext(t.Context(),
		"INSERT INTO orders (user_id, number, status, accrual, created_at, updated_at) "+
			"VALUES (1, 'test', 'PROCESSED',10.2, now(), now()), (1, 'test2', 'NEW', 0, now(), now()), (2, 'test3', 'PROCESSING', 13.1, now(), now())",
	)
	require.NoError(t, err)

	orders, err := repo.FindAllByUser(t.Context(), uint64(1))
	require.NoError(t, err)

	assert.Len(t, orders, 2)

	orders, err = repo.FindAllByUser(t.Context(), uint64(2))
	require.NoError(t, err)

	assert.Len(t, orders, 1)
}

func TestOrderRepositoryCreateNewWithdraw(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now())",
	)
	require.NoError(t, err)

	tx, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	order, err := repo.CreateNewWithdraw(t.Context(), tx, 1, "2134234234", 10)
	require.NoError(t, err)
	assert.NotEmpty(t, order)

	_, err = repo.CreateNewWithdraw(t.Context(), tx, 1, "2134234234", 10)
	assert.ErrorIs(t, ErrOrderWithdrawAlreadyExists, err)
}

func TestOrderRepositoryFindAllWithdrawByUser(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now())",
	)
	require.NoError(t, err)

	tx, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	_, err = repo.CreateNewWithdraw(t.Context(), tx, 1, "2134234234", 10)
	require.NoError(t, err)

	_, err = repo.CreateNewWithdraw(t.Context(), tx, 1, "12314135415", 100)
	require.NoError(t, err)
	_ = tx.Commit()

	withdrawals, err := repo.FindAllWithdrawByUser(t.Context(), uint64(1))
	require.NoError(t, err)
	assert.Len(t, withdrawals, 2)
}

func TestOrderRepositoryFindAllByStatus(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now())",
	)
	require.NoError(t, err)

	_, err = repo.CreateNew(t.Context(), 1, "test")
	require.NoError(t, err)
	_, err = repo.CreateNew(t.Context(), 1, "test2")
	require.NoError(t, err)
	_, err = repo.CreateNew(t.Context(), 1, "test3")
	require.NoError(t, err)

	_, err = db.ExecContext(
		t.Context(),
		`UPDATE orders SET status = CASE
              	WHEN number = 'test' THEN 'INVALID'::order_status
    			WHEN number = 'test2' THEN 'PROCESSING'::order_status
    			WHEN number = 'test3' THEN 'PROCESSED'::order_status
				END
              `,
	)
	require.NoError(t, err)

	orders, err := repo.FindAllByStatus(t.Context(), []model.OrderStatus{model.StatusInvalid})
	require.NoError(t, err)
	assert.Len(t, orders, 1)

	orders, err = repo.FindAllByStatus(t.Context(), []model.OrderStatus{model.StatusInvalid, model.StatusProcessed})
	require.NoError(t, err)
	assert.Len(t, orders, 2)
}

func TestOrderRepositoryUpdateStatus(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)
	repo := getOrderRepo(t, db)

	_, err := db.ExecContext(
		t.Context(),
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (1, 'test', 'test', now())",
	)
	require.NoError(t, err)

	_, err = repo.CreateNew(t.Context(), 1, "test")
	require.NoError(t, err)

	tx, err := db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	order, err := repo.UpdateAccrualStatus(t.Context(), tx, "test", model.StatusProcessed, 10.12)
	require.NoError(t, err)
	assert.Equal(t, model.StatusProcessed, order.Status)
	assert.Equal(t, model.Money(10.12), order.Accrual)
}
