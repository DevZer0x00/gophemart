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
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrNotEnoughFunds    = errors.New("not enough funds")
)

// UserRepository репозиторий модели model.User
type UserRepository struct {
	db              *sql.DB
	logger          *zerolog.Logger
	retryableHelper *helper.RetryableHelper
}

// NewUserRepository создает и возвращает ссылку на экземпляр репозитория
func NewUserRepository(db *sql.DB, logger *zerolog.Logger, retryableHelper *helper.RetryableHelper) *UserRepository {
	return &UserRepository{
		db:              db,
		logger:          logger,
		retryableHelper: retryableHelper,
	}
}

// FindByCredential ищет и возвращает ссылку на пользователя, если найдено совпадение - иначе nil
func (rep *UserRepository) FindByCredential(ctx context.Context, login, passwordHash string) (*model.User, error) {
	user := &model.User{
		ID: new(uint64),
	}

	err := rep.retryableHelper.Run(ctx, func() error {
		row := rep.db.QueryRowContext(
			ctx,
			"SELECT id, username, password_hash, balance, withdrawn, created_at, updated_at FROM users WHERE username = $1 AND password_hash = $2",
			login,
			passwordHash,
		)
		err := row.Scan(user.ID, &user.Username, &user.PasswordHash, &user.Balance, &user.Withdrawn, &user.CreatedAt, &user.UpdatedAt)
		if helper.IsNoRows(err) {
			return ErrUserNotFound
		}

		return err
	})

	return user, err
}

// FindByID возвращает пользователя по переданному id
func (rep *UserRepository) FindByID(ctx context.Context, userID uint64) (*model.User, error) {
	user := &model.User{
		ID: new(uint64),
	}

	err := rep.retryableHelper.Run(ctx, func() error {
		row := rep.db.QueryRowContext(
			ctx,
			"SELECT id, username, password_hash, balance, withdrawn, created_at, updated_at FROM users WHERE id = $1",
			userID,
		)
		err := row.Scan(user.ID, &user.Username, &user.PasswordHash, &user.Balance, &user.Withdrawn, &user.CreatedAt, &user.UpdatedAt)
		if helper.IsNoRows(err) {
			return ErrUserNotFound
		}

		return err
	})

	return user, err
}

// FindByIDLock возвращает пользователя по переданному id с блокировкой
func (rep *UserRepository) FindByIDLock(ctx context.Context, tx *sql.Tx, userID uint64) (*model.User, error) {
	user := &model.User{
		ID: new(uint64),
	}

	err := rep.retryableHelper.Run(ctx, func() error {
		row := tx.QueryRowContext(
			ctx,
			"SELECT id, username, password_hash, balance, withdrawn, created_at, updated_at FROM users WHERE id = $1 FOR UPDATE",
			userID,
		)
		err := row.Scan(user.ID, &user.Username, &user.PasswordHash, &user.Balance, &user.Withdrawn, &user.CreatedAt, &user.UpdatedAt)
		if helper.IsNoRows(err) {
			return ErrUserNotFound
		}

		return err
	})

	return user, err
}

// CreateNew сохраняет модель пользователя в базе, если пользователь существует, то обновляет хэш пароля, иначе создает запись в таблице
func (rep *UserRepository) CreateNew(ctx context.Context, model *model.User) (*model.User, error) {
	var id uint64

	err := rep.retryableHelper.Run(ctx, func() error {
		row := rep.db.QueryRowContext(
			ctx,
			"INSERT INTO users (username, password_hash, created_at) VALUES ($1, $2, $3) RETURNING id",
			model.Username,
			model.PasswordHash,
			model.CreatedAt,
		)
		err := row.Scan(&id)
		if helper.IsDuplicateError(err) {
			return ErrUserAlreadyExists
		}

		return err
	})

	if err == nil {
		model.ID = &id
	}

	return model, err
}

// IncreaseBalanceTx увеличивает баланс пользователя на переданное значение
func (rep *UserRepository) IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, userID uint64, amount float64) error {
	_, err := tx.ExecContext(
		ctx,
		"UPDATE users SET balance = balance + $1 WHERE id = $2",
		amount,
		userID,
	)
	if err != nil {
		return err
	}

	return nil
}

// WithdrawBalanceTx списывает amount с баланса пользователя, если на балансе больше или равно переданному значению, иначе ошибка
func (rep *UserRepository) WithdrawBalanceTx(ctx context.Context, tx *sql.Tx, userID uint64, amount float64) error {
	res, err := tx.ExecContext(
		ctx,
		"UPDATE users SET balance = balance - $2, withdrawn = withdrawn + $2 WHERE id = $1 AND balance >= $2",
		userID,
		amount,
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotEnoughFunds
	}

	return err
}
