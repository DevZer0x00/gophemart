package middleware

//go:generate mockgen -source=auth.go -destination=../../mocks/middleware/mock_auth.go -package=middleware

import (
	"context"
	"errors"
	"gophemart/internal/http/handler"
	"gophemart/internal/service"
	"net/http"
	"strings"

	"github.com/rs/zerolog"
)

// UserIDTokenService сервис распаршивающий токен и сохраняющий в контексте
type UserIDTokenService interface {
	ParseStoreUserIDCtx(ctx context.Context, signedToken string) (context.Context, error)
}

// AuthMiddleware мидлвор аутентификации
func AuthMiddleware(tokenService UserIDTokenService, logger *zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			signedToken, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			signedToken = strings.TrimSpace(signedToken)

			if signedToken == "" || !found {
				handler.NotAuthorized(w)
				return
			}

			ctx, err := tokenService.ParseStoreUserIDCtx(r.Context(), signedToken)
			if errors.Is(err, service.ErrInvalidToken) {
				handler.NotAuthorized(w)
				return
			}
			if err != nil {
				handler.InternalError(w, logger, "auth parse store user id err", err)
				return
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
