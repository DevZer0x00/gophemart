package service_test

import (
	"context"
	"database/sql"
	mock "gophemart/internal/mocks/service"
	"gophemart/internal/model"
	"gophemart/internal/service"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/mock/gomock"
)

func TestAccrualServiceRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := &sql.DB{}

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		orderRepository := mock.NewMockUserOrderRepository(ctrl)
		orderRepository.EXPECT().FindAllByStatus(gomock.Any(), gomock.Any()).Return([]*model.Order{}, nil).AnyTimes()

		userRepository := mock.NewMockUserRepository(ctrl)

		orderService := service.NewUserOrderService(orderRepository)
		balanceService := service.NewUserBalanceService(db, userRepository, orderRepository)
		logger := zerolog.New(io.Discard)

		apiClient := mock.NewMockAccrualAPIClient(ctrl)
		accrualService := service.NewAccrualService(db, apiClient, orderService, balanceService, &logger)

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		doneCh := make(chan struct{}, 1)
		accrualService.Run(ctx, doneCh)
		<-doneCh
	})
}
