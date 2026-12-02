package app

import (
	"context"
	"database/sql"
	"errors"
	"gophemart/internal/config"
	"gophemart/internal/helper"
	"gophemart/internal/http/api"
	"gophemart/internal/http/router"
	"gophemart/internal/repository"
	"gophemart/internal/service"
	"gophemart/migrations"
	"net"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
	"resty.dev/v3"
)

// RunServer запускает сервер
func RunServer(ctx context.Context, listener net.Listener, cfg *config.Config, logger *zerolog.Logger) error {
	logger.Info().Msg("starting server")

	db, err := sql.Open("pgx", cfg.Database.URI)
	if err != nil {
		return err
	}
	err = migrations.RunMigrations(db)
	if err != nil {
		return err
	}

	pgxRetryableHelper := helper.NewPGXRetryableHelper(logger)

	userRepository := repository.NewUserRepository(db, logger, pgxRetryableHelper)
	hasherService := service.NewHasherService(cfg.SecretKey)
	tokenGenerator := service.NewJwtTokenService(cfg.SecretKey)
	userAuthService := service.NewUserAuthService(userRepository, hasherService, tokenGenerator)

	userOrderRepository := repository.NewOrderRepository(db, logger, pgxRetryableHelper)
	userOrderService := service.NewUserOrderService(userOrderRepository)

	userBalanceService := service.NewUserBalanceService(db, userRepository, userOrderRepository)

	client := resty.New().SetBaseURL(cfg.AccrualSystemAddress).SetDebug(true).SetDebugLogFormatter(resty.DebugLogJSONFormatter)
	accrualApiClient := api.NewAccrualClient(client, logger)
	accrualService := service.NewAccrualService(db, accrualApiClient, userOrderService, userBalanceService, logger)

	routes := router.NewRouter(&router.NewRouterParams{
		Logger:             logger,
		UserAuthService:    userAuthService,
		UserOrderService:   userOrderService,
		UserBalanceService: userBalanceService,
	})

	srv := http.Server{
		Handler: routes,
	}

	ch := make(chan error)

	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	go func() {
		accrualService.Run(ctx)
	}()

	for {
		select {
		case <-ctx.Done():
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			logger.Info().Msg("shutting down server")

			if err := srv.Shutdown(shutdownCtx); err != nil {
				logger.Error().Err(err).Msg("shutdown server")
			}

			return nil
		case err := <-ch:
			return err
		}
	}
}
