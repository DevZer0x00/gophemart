package handler

//go:generate mockgen -source=user.go -destination=../../mocks/handler/mock_user.go -package=handler

import (
	"context"
	"encoding/json"
	"errors"
	"gophemart/internal/repository"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/rs/zerolog"
)

type UserHandler struct {
	authService AuthService
	validate    *validator.Validate
	logger      *zerolog.Logger
}

type loginRequest struct {
	Username string `json:"login" validate:"required,notblank"`
	Password string `json:"password" validate:"required,notblank"`
}

type registerRequest struct {
	Username string `json:"login" validate:"required,notblank"`
	Password string `json:"password" validate:"required,notblank"`
}

// AuthService интерфейс сервиса регистрации/авторизации
type AuthService interface {
	Register(ctx context.Context, username, password string) (string, error)
	Login(ctx context.Context, username, password string) (string, error)
}

func NewUserHandler(authService AuthService, logger *zerolog.Logger) *UserHandler {
	validate := validator.New()
	_ = validate.RegisterValidation("notblank", validators.NotBlank)

	return &UserHandler{
		authService: authService,
		validate:    validate,
		logger:      logger,
	}
}

// Login авторизация пользователя
func (h *UserHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			InternalError(w, h.logger, "read body", err)
			return
		}

		requestParam := &loginRequest{}
		err = json.Unmarshal(body, &requestParam)
		if err != nil {
			BadRequest(w)
			return
		}

		err = h.validate.Struct(requestParam)
		if err != nil {
			BadRequest(w)
			return
		}

		signedToken, err := h.authService.Login(r.Context(), requestParam.Username, requestParam.Password)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				NotAuthorized(w)
				return
			}

			InternalError(w, h.logger, "login", err)
			return
		}

		WithAuthToken(w, signedToken)
		w.WriteHeader(http.StatusOK)
	}
}

// Register регистрация пользователя
func (h *UserHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			InternalError(w, h.logger, "read body", err)
			return
		}

		requestParam := &registerRequest{}
		err = json.Unmarshal(body, &requestParam)
		if err != nil {
			BadRequest(w)
			return
		}

		err = h.validate.Struct(requestParam)
		if err != nil {
			BadRequest(w)
			return
		}

		signedToken, err := h.authService.Register(r.Context(), requestParam.Username, requestParam.Password)
		if err != nil {
			if errors.Is(err, repository.ErrUserAlreadyExists) {
				AlreadyExists(w)
				return
			}

			InternalError(w, h.logger, "register", err)
			return
		}

		WithAuthToken(w, signedToken)
		w.WriteHeader(http.StatusOK)
	}
}
