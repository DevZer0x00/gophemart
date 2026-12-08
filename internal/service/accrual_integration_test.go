//go:build integration

package service_test

import (
	"context"
	"gophemart/internal/helper"
	mock "gophemart/internal/mocks/service"
	"gophemart/internal/model"
	"gophemart/internal/repository"
	"gophemart/internal/service"
	"io"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAccrualServiceUpdateStatus(t *testing.T) {
	db := helper.OpenAndPrepareDB(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logger := zerolog.New(io.Discard)

	userRepository := repository.NewUserRepository(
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
	user, err := userRepository.CreateNew(t.Context(), model.CreateNewUser("test", "test"))
	require.NoError(t, err)

	orderRepository := repository.NewOrderRepository(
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
	_, err = orderRepository.CreateNew(t.Context(), *user.ID, "testOrder")
	require.NoError(t, err)

	orderService := service.NewUserOrderService(orderRepository)
	balanceService := service.NewUserBalanceService(db, userRepository, orderRepository)

	apiClient := mock.NewMockAccrualAPIClient(ctrl)
	apiClient.EXPECT().GetStatus(gomock.Any(), "testOrder").Return(&service.AccrualStatusResponse{
		Order:  "testOrder",
		Status: service.AccrualStatusProcessed,
		Amount: 10.12,
	}, nil)

	accrualService := service.NewAccrualService(db, apiClient, orderService, balanceService, &logger)

	ctx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
	defer cancel()

	doneCh := make(chan struct{}, 1)
	accrualService.Run(ctx, doneCh)
	<-doneCh

	order, err := orderRepository.FindByNumber(t.Context(), "testOrder")
	assert.NoError(t, err)
	assert.Equal(t, model.StatusProcessed, order.Status)

	user, err = userRepository.FindByID(t.Context(), *user.ID)
	require.NoError(t, err)
	assert.Equal(t, 10.12, float64(user.Balance))
}
