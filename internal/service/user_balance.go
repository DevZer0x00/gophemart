package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gophemart/internal/helper"
	"gophemart/internal/model"
)

var (
	ErrBadInput = errors.New("bad input")
)

// UserBalanceService сервис управления балансом пользователя
type UserBalanceService struct {
	db        *sql.DB
	userRepo  UserRepository
	orderRepo UserOrderRepository
}

func NewUserBalanceService(db *sql.DB, userRepo UserRepository, orderRepo UserOrderRepository) *UserBalanceService {
	return &UserBalanceService{
		db:        db,
		userRepo:  userRepo,
		orderRepo: orderRepo,
	}
}

// GetUserBalance возвращает текущий баланс пользователя
func (s *UserBalanceService) GetUserBalance(ctx context.Context, userID uint64) (*model.UserBalance, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &model.UserBalance{
		Balance:   user.Balance,
		Withdrawn: user.Withdrawn,
	}, nil
}

// WithdrawBalance списывает баланс пользователя
func (s *UserBalanceService) WithdrawBalance(
	ctx context.Context,
	userID uint64,
	orderNumber string,
	sum float64,
) error {
	if sum <= 0 || !helper.LuhnCheck(orderNumber) {
		return ErrBadInput
	}

	withdrawn, err := s.orderRepo.FindUserWithdrawByNumber(ctx, userID, orderNumber)
	if err != nil && !helper.IsNoRows(err) {
		return err
	}

	if withdrawn != nil {
		if withdrawn.Sum == model.Money(sum) {
			return nil
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	_, err = s.userRepo.FindByIDLock(ctx, tx, userID)
	if err != nil {
		err2 := tx.Rollback()
		if err2 != nil {
			return fmt.Errorf("%w, %w", err, err2)
		}

		return err
	}

	err = s.userRepo.WithdrawBalanceTx(ctx, tx, userID, sum)
	if err != nil {
		err2 := tx.Rollback()
		if err2 != nil {
			return fmt.Errorf("%w, %w", err, err2)
		}

		return err
	}

	_, err = s.orderRepo.CreateNewWithdraw(ctx, tx, userID, orderNumber, sum)
	if err != nil {
		err2 := tx.Rollback()
		if err2 != nil {
			return fmt.Errorf("%w, %w", err, err2)
		}

		return err
	}

	return tx.Commit()
}

// GetWithdrawals возвращает все списания переданного пользователя
func (s *UserBalanceService) GetWithdrawals(ctx context.Context, userID uint64) ([]*model.OrderWithdraw, error) {
	return s.orderRepo.FindAllWithdrawByUser(ctx, userID)
}

func (s *UserBalanceService) IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, userID uint64, amount float64) error {
	_, err := s.userRepo.FindByIDLock(ctx, tx, userID)
	if err != nil {
		return err
	}

	return s.userRepo.IncreaseBalanceTx(ctx, tx, userID, amount)
}
