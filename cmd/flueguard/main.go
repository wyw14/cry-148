package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-148/internal/api"
	"github.com/wyw14/cry-148/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	now := time.Now().UTC()
	dataDirectory := valueOrDefault("FLUEGUARD_DATA", filepath.Join(".data", "flueguard"))
	webDirectory := valueOrDefault("FLUEGUARD_WEB", "web")
	address := valueOrDefault("FLUEGUARD_ADDR", "127.0.0.1:21248")
	runtime, err := service.NewRuntime(ctx, dataDirectory, now)
	if err != nil {
		return err
	}
	defer func() { _ = runtime.Close() }()
	if err := runtime.Bootstrap(now); err != nil {
		return err
	}
	server := &http.Server{
		Addr:              address,
		Handler:           api.NewRouter(runtime, webDirectory),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	result := make(chan error, 1)
	go func() {
		result <- server.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-result:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func valueOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
