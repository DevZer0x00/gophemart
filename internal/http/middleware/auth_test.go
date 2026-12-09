package middleware

import (
	mock "gophemart/internal/mocks/middleware"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAuthMiddlewareFail(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
	}{
		{
			name:       "no auth header",
			authHeader: "",
		},
		{
			name:       "bad auth header",
			authHeader: "invalid",
		},
		{
			name:       "bad auth header 2",
			authHeader: "Bearer   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			tokenService := mock.NewMockUserIDTokenService(ctrl)
			logger := zerolog.New(io.Discard)

			middleware := AuthMiddleware(tokenService, &logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Fail(t, "Next called")
			}))

			request := httptest.NewRequest(http.MethodGet, "/authorized", nil)
			request.Header.Set("Authorization", tt.authHeader)

			w := httptest.NewRecorder()

			middleware.ServeHTTP(w, request)
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestAuthMiddlewareSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tokenService := mock.NewMockUserIDTokenService(ctrl)
	tokenService.EXPECT().ParseStoreUserIDCtx(gomock.Any(), "test").Times(1).Return(t.Context(), nil)

	logger := zerolog.New(io.Discard)

	middleware := AuthMiddleware(tokenService, &logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/authorized", nil)
	request.Header.Set("Authorization", "Bearer test")

	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, request)
	assert.Equal(t, http.StatusOK, w.Code)
}
