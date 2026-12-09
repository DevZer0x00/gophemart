package handler

import (
	"bytes"
	mock "gophemart/internal/mocks/handler"
	"gophemart/internal/model"
	"gophemart/internal/repository"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestBalanceHandlerGetUserBalance(t *testing.T) {
	ctrl := gomock.NewController(t)
	balanceService := mock.NewMockBalanceService(ctrl)
	balanceService.EXPECT().GetUserBalance(gomock.Any(), uint64(1)).Times(1).Return(&model.UserBalance{
		Balance:   10.2,
		Withdrawn: 22.2,
	}, nil)

	contextUserID := mock.NewMockContextUserID(ctrl)
	contextUserID.EXPECT().GetUserIDFromContext(gomock.Any()).Return(uint64(1), nil).MaxTimes(1)
	logger := zerolog.New(io.Discard)

	h := NewBalanceHandler(balanceService, contextUserID, &logger)
	request := httptest.NewRequest(http.MethodGet, "/get/balance", nil)
	w := httptest.NewRecorder()

	h.GetUserBalance().ServeHTTP(w, request)
	resp := w.Result()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestBalanceHandlerWithdrawBalance(t *testing.T) {
	tests := []struct {
		name                 string
		body                 string
		err                  error
		expectedResponseCode int
	}{
		{
			name:                 "not enough balance",
			body:                 `{"order" : "5498123453", "sum": 10.34}`,
			err:                  repository.ErrNotEnoughFunds,
			expectedResponseCode: http.StatusPaymentRequired,
		},
		{
			name:                 "success",
			body:                 `{"order" : "5498123453", "sum": 10.34}`,
			err:                  nil,
			expectedResponseCode: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			balanceService := mock.NewMockBalanceService(ctrl)
			balanceService.EXPECT().WithdrawBalance(gomock.Any(), uint64(1), gomock.Any(), gomock.Any()).Return(tt.err).MaxTimes(1)

			contextUserID := mock.NewMockContextUserID(ctrl)
			contextUserID.EXPECT().GetUserIDFromContext(gomock.Any()).Return(uint64(1), nil).MaxTimes(1)
			logger := zerolog.New(io.Discard)

			h := NewBalanceHandler(balanceService, contextUserID, &logger)
			request := httptest.NewRequest(http.MethodGet, "/balance/withdraw", bytes.NewReader([]byte(tt.body)))
			w := httptest.NewRecorder()

			h.WithdrawBalance().ServeHTTP(w, request)
			resp := w.Result()

			assert.Equal(t, tt.expectedResponseCode, resp.StatusCode)
		})
	}
}

func TestBalanceHandlerGetWithdrawals(t *testing.T) {
	ctrl := gomock.NewController(t)
	balanceService := mock.NewMockBalanceService(ctrl)
	balanceService.EXPECT().
		GetWithdrawals(gomock.Any(), uint64(1)).
		Return(
			[]*model.OrderWithdraw{
				&model.OrderWithdraw{
					UserID:    1,
					Number:    "23532452435",
					Sum:       100.22,
					CreatedAt: time.Now(),
				},
				&model.OrderWithdraw{
					UserID:    1,
					Number:    "23532452435",
					Sum:       103.22,
					CreatedAt: time.Now(),
				},
			},
			nil,
		).
		MaxTimes(1)

	contextUserID := mock.NewMockContextUserID(ctrl)
	contextUserID.EXPECT().GetUserIDFromContext(gomock.Any()).Return(uint64(1), nil).MaxTimes(1)
	logger := zerolog.New(io.Discard)

	h := NewBalanceHandler(balanceService, contextUserID, &logger)

	request := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	w := httptest.NewRecorder()

	h.GetWithdrawals().ServeHTTP(w, request)
	resp := w.Result()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.NotEmpty(t, body)
}
