package repository

import (
	"context"
	"database/sql"
	"errors"
	"gophemart/internal/helper"
	"gophemart/internal/model"

	"github.com/rs/zerolog"
)

var (
	ErrOrderAlreadyExists         = errors.New("order already exists")
	ErrOrderWithdrawAlreadyExists = errors.New("order withdraw already exists")
)

// OrderRepository репозиторий заказов
type OrderRepository struct {
	db              *sql.DB
	logger          *zerolog.Logger
	retryableHelper *helper.RetryableHelper
}

// NewOrderRepository создает и возвращает ссылку на экземпляр репозитория
func NewOrderRepository(db *sql.DB, logger *zerolog.Logger, retryableHelper *helper.RetryableHelper) *OrderRepository {
	return &OrderRepository{
		db:              db,
		logger:          logger,
		retryableHelper: retryableHelper,
	}
}

// CreateNew создает новый заказ в системе
func (rep *OrderRepository) CreateNew(ctx context.Context, userID uint64, number string) (*model.Order, error) {
	order := model.CreateNewOrder(userID, number)

	err := rep.retryableHelper.Run(ctx, func() error {
		_, err := rep.db.ExecContext(
			ctx,
			"INSERT INTO orders (user_id, number, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)",
			order.UserID,
			order.Number,
			order.Status,
			order.CreatedAt,
			order.UpdatedAt,
		)
		if helper.IsDuplicateError(err) {
			return ErrOrderAlreadyExists
		}

		return err
	})

	return order, err
}

// FindByNumber возвращает заказ по переданному номеру
func (rep *OrderRepository) FindByNumber(ctx context.Context, number string) (*model.Order, error) {
	order := &model.Order{}

	err := rep.retryableHelper.Run(ctx, func() error {
		row := rep.db.QueryRowContext(
			ctx,
			"SELECT user_id, number, status, accrual, created_at, updated_at FROM orders WHERE number = $1",
			number,
		)

		err := row.Scan(&order.UserID, &order.Number, &order.Status, &order.Accrual, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return err
		}

		return nil
	})

	return order, err
}

func (rep *OrderRepository) processRows(orders []*model.Order, rows *sql.Rows, err error) ([]*model.Order, error) {
	if err != nil {
		return orders, err
	}

	defer rows.Close()
	for rows.Next() {
		order := &model.Order{}

		err = rows.Scan(&order.UserID, &order.Number, &order.Status, &order.Accrual, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return orders, err
		}

		orders = append(orders, order)
	}

	if rows.Err() != nil {
		return orders, rows.Err()
	}

	return orders, nil
}

// FindAllByUser возвращает все заказы указанного пользователя
func (rep *OrderRepository) FindAllByUser(ctx context.Context, userID uint64) ([]*model.Order, error) {
	orders := make([]*model.Order, 0)

	err := rep.retryableHelper.Run(ctx, func() error {
		rows, err := rep.db.QueryContext(
			ctx,
			`SELECT user_id, number, status, accrual, created_at, updated_at 
					FROM orders
					WHERE user_id = $1
					ORDER BY created_at DESC`,
			userID,
		)
		orders, err = rep.processRows(orders, rows, err)

		return err
	})

	return orders, err
}

// FindAllByStatus возвращает все заказы с переданными статусами
func (rep *OrderRepository) FindAllByStatus(ctx context.Context, statuses []model.OrderStatus) ([]*model.Order, error) {
	orders := make([]*model.Order, 0)
	queryStatuses := make([]string, len(statuses))
	for i, status := range statuses {
		queryStatuses[i] = string(status)
	}

	err := rep.retryableHelper.Run(ctx, func() error {
		rows, err := rep.db.QueryContext(
			ctx,
			`SELECT user_id, number, status, accrual, created_at, updated_at 
					FROM orders
					WHERE status = ANY($1)
					ORDER BY created_at DESC`,
			queryStatuses,
		)
		orders, err = rep.processRows(orders, rows, err)

		return err
	})

	return orders, err
}

// CreateNewWithdraw создает новое списание
func (rep *OrderRepository) CreateNewWithdraw(
	ctx context.Context,
	tx *sql.Tx,
	userID uint64,
	number string,
	sum float64,
) (*model.OrderWithdraw, error) {
	orderWithdraw := model.CreateNewWithdraw(userID, number, sum)

	err := rep.retryableHelper.Run(ctx, func() error {
		_, err := tx.ExecContext(
			ctx,
			"INSERT INTO order_withdraw (user_id, number, sum, created_at) VALUES ($1, $2, $3, $4)",
			orderWithdraw.UserID,
			orderWithdraw.Number,
			orderWithdraw.Sum,
			orderWithdraw.CreatedAt,
		)
		if helper.IsDuplicateError(err) {
			return ErrOrderWithdrawAlreadyExists
		}

		return err
	})

	return orderWithdraw, err
}

func (rep *OrderRepository) FindUserWithdrawByNumber(ctx context.Context, userID uint64, number string) (*model.OrderWithdraw, error) {
	withdraw := &model.OrderWithdraw{}

	err := rep.retryableHelper.Run(ctx, func() error {
		row := rep.db.QueryRowContext(
			ctx,
			`SELECT user_id, number, sum, created_at 
					FROM order_withdraw
					WHERE user_id = $1 AND number = $2
					ORDER BY created_at DESC`,
			userID,
			number,
		)

		err := row.Scan(&withdraw.UserID, &withdraw.Number, &withdraw.Sum, &withdraw.CreatedAt)
		if err != nil {
			return err
		}

		return nil
	})

	return withdraw, err
}

// FindAllWithdrawByUser возвращает все заказы указанного пользователя
func (rep *OrderRepository) FindAllWithdrawByUser(ctx context.Context, userID uint64) ([]*model.OrderWithdraw, error) {
	withdrawals := make([]*model.OrderWithdraw, 0)

	err := rep.retryableHelper.Run(ctx, func() error {
		rows, err := rep.db.QueryContext(
			ctx,
			`SELECT user_id, number, sum, created_at 
					FROM order_withdraw
					WHERE user_id = $1
					ORDER BY created_at DESC`,
			userID,
		)
		if err != nil {
			return err
		}

		defer rows.Close()
		for rows.Next() {
			withdraw := &model.OrderWithdraw{}

			err = rows.Scan(&withdraw.UserID, &withdraw.Number, &withdraw.Sum, &withdraw.CreatedAt)
			if err != nil {
				return err
			}

			withdrawals = append(withdrawals, withdraw)
		}

		if rows.Err() != nil {
			return rows.Err()
		}

		return nil
	})

	return withdrawals, err
}

// UpdateAccrualStatus обновляет статус заказа, начисления в рамках переданной транзакции
func (rep *OrderRepository) UpdateAccrualStatus(
	ctx context.Context,
	tx *sql.Tx,
	number string,
	status model.OrderStatus,
	amount float64,
) (*model.Order, error) {
	order := &model.Order{}

	err := rep.retryableHelper.Run(ctx, func() error {
		_, err := tx.ExecContext(ctx, "UPDATE orders SET status = $1, accrual = $2 WHERE number = $3", status, amount, number)
		if err != nil {
			return err
		}

		row := tx.QueryRowContext(
			ctx,
			"SELECT user_id, number, status, accrual, created_at, updated_at FROM orders WHERE number = $1",
			number,
		)

		err = row.Scan(&order.UserID, &order.Number, &order.Status, &order.Accrual, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}
