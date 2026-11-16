package handler

//go:generate mockgen -source=order.go -destination=../../mocks/handler/mock_order.go -package=handler

import (
	"context"
	"encoding/json"
	"errors"
	"gophemart/internal/model"
	"gophemart/internal/service"
	"io"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/rs/zerolog"
)

type OrderHandler struct {
	orderService  OrderService
	contextUserID ContextUserID
	validate      *validator.Validate
	logger        *zerolog.Logger
}

// OrderService интерфейс сервиса взаимодействия с заказами
type OrderService interface {
	UploadOrder(ctx context.Context, userID uint64, number string) (*model.Order, error)
	GetAllOrders(ctx context.Context, userID uint64) ([]*model.Order, error)
}

type orderListResponse struct {
	Number     string   `json:"number"`
	Status     string   `json:"status"`
	Accrual    *float64 `json:"accrual,omitempty"`
	UploadedAt string   `json:"uploaded_at"`
}

func NewOrderHandler(orderService OrderService, contextUserID ContextUserID, logger *zerolog.Logger) *OrderHandler {
	validate := validator.New()
	_ = validate.RegisterValidation("notblank", validators.NotBlank)
	_ = validate.RegisterValidation("luhn", Luhn)

	return &OrderHandler{
		orderService:  orderService,
		contextUserID: contextUserID,
		validate:      validate,
		logger:        logger,
	}
}

// UploadOrder хэндлер загрузки пользователем заказа
func (h *OrderHandler) UploadOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			InternalError(w, h.logger, "read body", err)
			return
		}

		orderNumber := string(body)
		err = h.validate.Var(orderNumber, "required,numeric,notblank,luhn")
		if err != nil {
			ValidationError(w)
			return
		}

		userID, err := h.contextUserID.GetUserIDFromContext(r.Context())
		if err != nil {
			InternalError(w, h.logger, "get user id from context", err)
			return
		}

		_, err = h.orderService.UploadOrder(r.Context(), userID, orderNumber)
		if errors.Is(err, service.ErrOrderAlreadyUploadedByUser) {
			w.WriteHeader(http.StatusOK)
			return
		}
		if errors.Is(err, service.ErrOrderAlreadyUploadedByAnotherUser) {
			AlreadyExists(w)
			return
		}
		if err != nil {
			InternalError(w, h.logger, "upload order", err)
			return
		}

		w.WriteHeader(http.StatusAccepted)
	}
}

// GetOrderList возвращает список заказов пользователя
func (h *OrderHandler) GetOrderList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.contextUserID.GetUserIDFromContext(r.Context())
		if err != nil {
			InternalError(w, h.logger, "get user id from context", err)
			return
		}

		orders, err := h.orderService.GetAllOrders(r.Context(), userID)
		if err != nil {
			InternalError(w, h.logger, "get all orders", err)
			return
		}

		if len(orders) == 0 {
			NoContent(w)
			return
		}

		response := make([]*orderListResponse, len(orders))

		for i, order := range orders {
			response[i] = &orderListResponse{
				Number:     order.Number,
				Status:     string(order.Status),
				Accrual:    nil,
				UploadedAt: order.CreatedAt.Format(time.RFC3339),
			}

			if order.Status == model.StatusProcessed {
				accrual := float64(order.Accrual)
				response[i].Accrual = &accrual
			}
		}

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			InternalError(w, h.logger, "json encode error", err)
			return
		}
	}
}
