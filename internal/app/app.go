package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/comment-tree/internal/config"
	"github.com/KulaginNikita/comment-tree/internal/di"
	pkglogger "github.com/KulaginNikita/comment-tree/pkg/logger"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	zapLog, err := pkglogger.New(cfg.Logger, cfg.App.Env)
	if err != nil {
		return fmt.Errorf("init zap logger: %w", err)
	}
	defer zapLog.Sync() //nolint:errcheck

	log, err := logger.InitLogger(logger.ZapEngine, cfg.App.Name, cfg.App.Env, logger.WithLevel(logger.InfoLevel))
	if err != nil {
		return fmt.Errorf("init wbf logger: %w", err)
	}

	container, err := di.NewContainer(context.Background(), cfg, log, zapLog)
	if err != nil {
		return fmt.Errorf("init di container: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.HTTP.Port,
		Handler:           container.Router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
	container.Closer.Add("http-server", func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, cfg.HTTP.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	serverErr := make(chan error, 1)
	go func() {
		log.Info("starting HTTP server", "port", cfg.HTTP.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server error", "error", err)
			serverErr <- err
		}
	}()

	shutdownErr := make(chan error, 1)
	go func() {
		shutdownErr <- container.Closer.WaitAndClose(cfg.HTTP.ShutdownTimeout)
	}()

	select {
	case err := <-serverErr:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		_ = container.Closer.CloseAll(shutdownCtx)
		return fmt.Errorf("http server: %w", err)
	case err := <-shutdownErr:
		return err
	}
}
