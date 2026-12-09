package handler_test

import (
	"bytes"
	"gophemart/internal/http/handler"
	"gophemart/internal/model"
	"gophemart/internal/service"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mock "gophemart/internal/mocks/handler"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandlerUploadOrder(t *testing.T) {
	tests := []struct {
		name                 string
		body                 string
		order                *model.Order
		err                  error
		expectedResponseCode int
	}{
		{
			name:                 "bad request 1",
			body:                 "",
			expectedResponseCode: http.StatusUnprocessableEntity,
		},
		{
			name:                 "bad request 2",
			body:                 "sadgfasdfasdf",
			expectedResponseCode: http.StatusUnprocessableEntity,
		},
		{
			name:                 "bad request 3",
			body:                 "      ",
			expectedResponseCode: http.StatusUnprocessableEntity,
		},
		{
			name:                 "success",
			body:                 "5498123453",
			order:                &model.Order{},
			err:                  nil,
			expectedResponseCode: http.StatusAccepted,
		},
		{
			name:                 "already uploaded by user",
			body:                 "5498123453",
			order:                nil,
			err:                  service.ErrOrderAlreadyUploadedByUser,
			expectedResponseCode: http.StatusOK,
		},
		{
			name:                 "already uploaded by another user",
			body:                 "5498123453",
			order:                nil,
			err:                  service.ErrOrderAlreadyUploadedByAnotherUser,
			expectedResponseCode: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			orderService := mock.NewMockOrderService(ctrl)
			orderService.EXPECT().UploadOrder(gomock.Any(), uint64(1), tt.body).Return(tt.order, tt.err).MaxTimes(1)

			contextUserID := mock.NewMockContextUserID(ctrl)
			contextUserID.EXPECT().GetUserIDFromContext(gomock.Any()).Return(uint64(1), nil).MaxTimes(1)
			logger := zerolog.New(io.Discard)

			h := handler.NewOrderHandler(orderService, contextUserID, &logger)

			request := httptest.NewRequest(http.MethodGet, "/upload/order", bytes.NewReader([]byte(tt.body)))
			w := httptest.NewRecorder()

			h.UploadOrder().ServeHTTP(w, request)
			resp := w.Result()

			assert.Equal(t, tt.expectedResponseCode, resp.StatusCode)
		})
	}
}

func TestHandlerGetOrderList(t *testing.T) {
	ctrl := gomock.NewController(t)
	orderService := mock.NewMockOrderService(ctrl)
	orderService.EXPECT().
		GetAllOrders(gomock.Any(), uint64(1)).
		Return(
			[]*model.Order{
				&model.Order{
					UserID:    1,
					Number:    "23532452435",
					Status:    model.StatusNew,
					Accrual:   0,
					CreatedAt: time.Now(),
				},
				&model.Order{
					UserID:    1,
					Number:    "134123412341234",
					Status:    model.StatusProcessed,
					Accrual:   10,
					CreatedAt: time.Now(),
				},
				&model.Order{
					UserID:    1,
					Number:    "3335353535353",
					Status:    model.StatusInvalid,
					Accrual:   0,
					CreatedAt: time.Now(),
				},
			},
			nil,
		).
		MaxTimes(1)

	contextUserID := mock.NewMockContextUserID(ctrl)
	contextUserID.EXPECT().GetUserIDFromContext(gomock.Any()).Return(uint64(1), nil).MaxTimes(1)
	logger := zerolog.New(io.Discard)

	h := handler.NewOrderHandler(orderService, contextUserID, &logger)

	request := httptest.NewRequest(http.MethodGet, "/upload/order", nil)
	w := httptest.NewRecorder()

	h.GetOrderList().ServeHTTP(w, request)
	resp := w.Result()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.NotEmpty(t, body)
}
