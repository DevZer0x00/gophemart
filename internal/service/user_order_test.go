package service_test

import (
	mock "gophemart/internal/mocks/service"
	"gophemart/internal/model"
	"gophemart/internal/repository"
	"gophemart/internal/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUserOrderServiceUploadOrderAlreadyExists(t *testing.T) {
	tests := []struct {
		name          string
		userID        uint64
		expectedError error
	}{
		{
			name:          "uploaded by user",
			userID:        uint64(1),
			expectedError: service.ErrOrderAlreadyUploadedByUser,
		},
		{
			name:          "uploaded by another user",
			userID:        uint64(2),
			expectedError: service.ErrOrderAlreadyUploadedByAnotherUser,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			orderRepository := mock.NewMockUserOrderRepository(ctrl)
			orderRepository.EXPECT().
				CreateNew(gomock.Any(), tt.userID, "test12").
				Return(nil, repository.ErrOrderAlreadyExists).
				Times(1)

			orderRepository.EXPECT().
				FindByNumber(gomock.Any(), "test12").
				Return(&model.Order{
					UserID: 1,
				}, nil).
				Times(1)

			orderService := service.NewUserOrderService(orderRepository)
			_, err := orderService.UploadOrder(t.Context(), tt.userID, "test12")
			assert.ErrorIs(t, tt.expectedError, err)
		})
	}

}
