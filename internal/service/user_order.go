package service

//go:generate mockgen -source=user_order.go -destination=../mocks/service/mock_user_order.go -package=service

import (
	"context"
	"database/sql"
	"errors"
	"gophemart/internal/model"
	"gophemart/internal/repository"
)

var (
	ErrOrderAlreadyUploadedByUser        = errors.New("order already uploaded by user")
	ErrOrderAlreadyUploadedByAnotherUser = errors.New("order already uploaded by another user")
)

// UserOrderRepository интерфейс репозитория
type UserOrderRepository interface {
	CreateNew(ctx context.Context, userID uint64, number string) (*model.Order, error)
	CreateNewWithdraw(ctx context.Context, tx *sql.Tx, userID uint64, number string, sum float64) (*model.OrderWithdraw, error)
	FindUserWithdrawByNumber(ctx context.Context, userID uint64, number string) (*model.OrderWithdraw, error)
	FindByNumber(ctx context.Context, number string) (*model.Order, error)
	FindAllByUser(ctx context.Context, userID uint64) ([]*model.Order, error)
	FindAllByStatus(ctx context.Context, statuses []model.OrderStatus) ([]*model.Order, error)
	FindAllWithdrawByUser(ctx context.Context, userID uint64) ([]*model.OrderWithdraw, error)
	UpdateAccrualStatus(ctx context.Context, tx *sql.Tx, number string, status model.OrderStatus, amount float64) (*model.Order, error)
}

// UserOrderService сервис по работе с заказами
type UserOrderService struct {
	repo UserOrderRepository
}

func NewUserOrderService(repo UserOrderRepository) *UserOrderService {
	return &UserOrderService{
		repo: repo,
	}
}

// UploadOrder загружает заказ пользователя в систему.
// Возвращает ошибку ErrOrderAlreadyUploadedByUser, если пользователь уже загрузил данный заказ,
// ErrOrderAlreadyUploadedByAnotherUser если заказ с переданным номер загрузил другой пользователь
func (s *UserOrderService) UploadOrder(ctx context.Context, userID uint64, number string) (*model.Order, error) {
	order, err := s.repo.CreateNew(ctx, userID, number)
	if errors.Is(err, repository.ErrOrderAlreadyExists) {
		order, err = s.repo.FindByNumber(ctx, number)
		if err != nil {
			return nil, err
		}

		if order.UserID == userID {
			return nil, ErrOrderAlreadyUploadedByUser
		}

		return nil, ErrOrderAlreadyUploadedByAnotherUser
	}
	if err != nil {
		return nil, err
	}

	return order, nil
}

// GetAllOrders возвращает все заказы переданного пользователя, упорядоченные по убыванию даты загрузки
func (s *UserOrderService) GetAllOrders(ctx context.Context, userID uint64) ([]*model.Order, error) {
	return s.repo.FindAllByUser(ctx, userID)
}

// GetOrderNumbersForAccrual возвращает номера заказов, по которым необходимо уточнить данные у системы лояльности
func (s *UserOrderService) GetOrderNumbersForAccrual(ctx context.Context) ([]string, error) {
	orders, err := s.repo.FindAllByStatus(ctx, []model.OrderStatus{model.StatusNew, model.StatusProcessing})
	if err != nil {
		return nil, err
	}

	numbers := make([]string, len(orders))

	for i := len(orders) - 1; i >= 0; i-- {
		numbers[i] = orders[i].Number
	}

	return numbers, nil
}

func (s *UserOrderService) UpdateOrderAccrualStatus(ctx context.Context, tx *sql.Tx, number string, status model.OrderStatus, amount float64) (*model.Order, error) {
	return s.repo.UpdateAccrualStatus(ctx, tx, number, status, amount)
}
