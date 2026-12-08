package handler

//go:generate mockgen -source=balance.go -destination=../../mocks/handler/mock_balance.go -package=handler

import (
	"context"
	"encoding/json"
	"errors"
	"gophemart/internal/model"
	"gophemart/internal/repository"
	"gophemart/internal/service"
	"io"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/rs/zerolog"
)

type ContextUserID interface {
	GetUserIDFromContext(ctx context.Context) (uint64, error)
}

type BalanceHandler struct {
	userBalanceService BalanceService
	contextUserID      ContextUserID
	validate           *validator.Validate
	logger             *zerolog.Logger
}

// BalanceService интерфейс сервиса взаимодействия с балансом пользователя
type BalanceService interface {
	GetUserBalance(ctx context.Context, userID uint64) (*model.UserBalance, error)
	WithdrawBalance(ctx context.Context, userID uint64, orderNumber string, sum float64) error
	GetWithdrawals(ctx context.Context, userID uint64) ([]*model.OrderWithdraw, error)
}

type balanceResponse struct {
	Current   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}

type withdrawRequest struct {
	OrderNumber string  `json:"order" validate:"required,numeric,notblank,luhn"`
	Sum         float64 `json:"sum" validate:"required,numeric,notblank,gte=0"`
}

type withdrawalsResponse struct {
	Number      string  `json:"order"`
	Sum         float64 `json:"sum"`
	ProcessedAt string  `json:"processed_at"`
}

func NewBalanceHandler(userBalanceService BalanceService, contextUserID ContextUserID, logger *zerolog.Logger) *BalanceHandler {
	validate := validator.New()
	_ = validate.RegisterValidation("notblank", validators.NotBlank)
	_ = validate.RegisterValidation("luhn", Luhn)

	return &BalanceHandler{
		userBalanceService: userBalanceService,
		contextUserID:      contextUserID,
		validate:           validate,
		logger:             logger,
	}
}

// GetUserBalance получение текущего баланса пользователя
func (h *BalanceHandler) GetUserBalance() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.contextUserID.GetUserIDFromContext(r.Context())
		if err != nil {
			InternalError(w, h.logger, "get user id from context", err)
			return
		}

		balance, err := h.userBalanceService.GetUserBalance(r.Context(), userID)
		if err != nil {
			InternalError(w, h.logger, "get balance of user", err)
			return
		}

		response := &balanceResponse{
			Current:   float64(balance.Balance),
			Withdrawn: float64(balance.Withdrawn),
		}

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			InternalError(w, h.logger, "json encode error", err)
			return
		}
	}
}

// WithdrawBalance создает списание и списывает баллы с баланса пользователя
func (h *BalanceHandler) WithdrawBalance() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.contextUserID.GetUserIDFromContext(r.Context())
		if err != nil {
			InternalError(w, h.logger, "get user id from context", err)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			InternalError(w, h.logger, "read body", err)
			return
		}

		request := &withdrawRequest{}
		err = json.Unmarshal(body, request)
		if err != nil {
			InternalError(w, h.logger, "json decode error", err)
			return
		}

		err = h.validate.Struct(request)
		if err != nil {
			ValidationError(w)
			return
		}

		err = h.userBalanceService.WithdrawBalance(r.Context(), userID, request.OrderNumber, request.Sum)
		if err != nil {
			if errors.Is(err, repository.ErrNotEnoughFunds) {
				PaymentRequired(w)
				return
			}

			if errors.Is(err, service.ErrBadInput) {
				ValidationError(w)
				return
			}

			InternalError(w, h.logger, "withdraw balance", err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func (h *BalanceHandler) GetWithdrawals() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.contextUserID.GetUserIDFromContext(r.Context())
		if err != nil {
			InternalError(w, h.logger, "get user id from context", err)
			return
		}

		withdrawals, err := h.userBalanceService.GetWithdrawals(r.Context(), userID)
		if err != nil {
			InternalError(w, h.logger, "get withdraws", err)
			return
		}

		if len(withdrawals) == 0 {
			NoContent(w)
			return
		}

		response := make([]*withdrawalsResponse, len(withdrawals))
		for i, withdrawal := range withdrawals {
			response[i] = &withdrawalsResponse{
				Number:      withdrawal.Number,
				Sum:         float64(withdrawal.Sum),
				ProcessedAt: withdrawal.CreatedAt.Format(time.RFC3339),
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
