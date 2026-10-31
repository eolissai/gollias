package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eolissai/gollias/internal/config/environment"
	"github.com/eolissai/gollias/internal/config/logger"
	"github.com/eolissai/gollias/internal/server"
)

func main() {
	slog.SetDefault(logger.New(slog.LevelInfo))

	if err := run(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	env, err := environment.Load()
	if err != nil {
		return err
	}

	slog.SetDefault(logger.New(env.LOG_LEVEL))
	slog.Debug("configuration loaded", "server_addr", env.SERVER_PORT, "log_level", env.LOG_LEVEL.String())

	srv := &http.Server{
		Handler:           server.New().Handler(),
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", env.SERVER_PORT)
	if err != nil {
		return err
	}

	slog.Info("http server listening", "addr", ln.Addr().String())

	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Serve(ln)
	}()

	select {
	case err := <-errChan:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutdown requested", "cause", context.Cause(ctx))
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	slog.Info("shutting down server")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	slog.Info("server stopped")
	return nil
}
