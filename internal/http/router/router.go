package router

import (
	"gophemart/internal/http/handler"
	"gophemart/internal/http/middleware"
	"gophemart/internal/service"

	"github.com/go-chi/chi/v5"
	coreMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
)

type NewRouterParams struct {
	UserAuthService    *service.UserAuthService
	UserOrderService   *service.UserOrderService
	UserBalanceService *service.UserBalanceService
	Logger             *zerolog.Logger
}

// NewRouter возвращает новый роутер
func NewRouter(params *NewRouterParams) *chi.Mux {
	router := chi.NewRouter()
	router.Use(
		middleware.RecoverMiddleware(params.Logger),
		middleware.GzipEncodedMiddleware(params.Logger),
		middleware.LoggingMiddleware(params.Logger),
		coreMiddleware.Compress(5, "text/html", "application/json"),
	)

	authHandler := handler.NewUserHandler(params.UserAuthService, params.Logger)
	router.Post("/api/user/register", authHandler.Register())
	router.Post("/api/user/login", authHandler.Login())

	orderHandler := handler.NewOrderHandler(params.UserOrderService, params.UserAuthService, params.Logger)

	balanceHandler := handler.NewBalanceHandler(params.UserBalanceService, params.UserAuthService, params.Logger)
	router.Route("/api/user", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(params.UserAuthService, params.Logger))

		r.Post("/orders", orderHandler.UploadOrder())
		r.Get("/orders", orderHandler.GetOrderList())

		r.Get("/balance", balanceHandler.GetUserBalance())
		r.Post("/balance/withdraw", balanceHandler.WithdrawBalance())
		r.Get("/withdrawals", balanceHandler.GetWithdrawals())
	})

	return router
}
