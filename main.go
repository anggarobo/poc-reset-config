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

	"poc-reset-config/config"
	"poc-reset-config/internal/database"
	"poc-reset-config/internal/handler"
)

var (
	commit    string
	version   string
	buildID   string
	buildDate string
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	manager := database.NewLogConnector(logger)
	watcher, err := config.NewWatcher(configPath, func(ctx context.Context, next config.Config) error {
		return manager.Reconnect(ctx, next.Database)
	}, logger)
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := manager.Reconnect(context.Background(), watcher.Current().Database); err != nil {
		logger.Error("initial database connect", "error", err)
		os.Exit(1)
	}
	logger.Info("watching config; edit the file to observe reloads", "path", configPath)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	const address = ":8080"
	listener, err := net.Listen("tcp", address)
	if err != nil {
		logger.Error("listen for info endpoint", "address", address, "error", err)
		os.Exit(1)
	}

	buildInfo := handler.BuildInfo{
		Commit:    commit,
		Version:   version,
		BuildID:   buildID,
		BuildDate: buildDate,
	}
	server := &http.Server{
		Handler:           handler.NewInfoHandler(func() string { return watcher.Current().App.Name }, buildInfo),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()
	logger.Info("info endpoint listening", "address", address, "path", "/")

	select {
	case <-ctx.Done():
		logger.Info("shutting down")
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("info endpoint stopped", "error", err)
		}
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown info endpoint", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			logger.Error("close info endpoint", "error", closeErr)
		}
	}
}
