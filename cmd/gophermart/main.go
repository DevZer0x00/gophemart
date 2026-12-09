package main

import (
	"context"
	"errors"
	"gophemart/internal/app"
	"gophemart/internal/config"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	logger := config.InitLog(os.Stdout)

	cfg, err := config.ParseAppOptions(os.Environ(), os.Args[1:])

	if err != nil {
		logger.
			Fatal().
			Err(err).
			Msg("error parsing gophemart options")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		logger.
			Fatal().
			Err(err).
			Msg("failed to start server")
	}

	defer func() {
		err = listener.Close()
		if err != nil {
			logger.
				Fatal().
				Err(err).
				Msg("could not close listener")
		}
	}()

	if err = app.RunServer(ctx, listener, cfg, logger); err != nil && !errors.Is(err, context.Canceled) {
		logger.
			Fatal().
			Err(err).
			Msg("failed to start server")
	}
}
