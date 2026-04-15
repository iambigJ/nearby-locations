package main

import (
	"context"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"nearby-locations/internal/app"
	"nearby-locations/pkg/env"
	"nearby-locations/pkg/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := env.Load(); err != nil {
		slog.Error("load env failed", slog.String("error", err.Error()))
		return
	}

	log := logger.New()

	container, err := app.NewContainer(ctx, log)
	if err != nil {
		log.Error("init app failed", slog.String("error", err.Error()))
		return
	}
	defer func() {
		if err := container.Close(); err != nil {
			log.Error("close resources failed", slog.String("error", err.Error()))
		}
	}()

	addr := env.GetString("ADDR", ":8080")
	grpcAddr := env.GetString("GRPC_ADDR", ":9090")

	httpServer := &http.Server{
		Addr:    addr,
		Handler: app.NewRouter(container),
	}

	grpcServer := app.NewGRPCServer(container)

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server error", slog.String("error", err.Error()))
			stop()
		}
	}()

	go func() {
		if err := app.ServeGRPC(grpcServer, grpcAddr, log); err != nil {
			log.Error("grpc server error", slog.String("error", err.Error()))
			stop()
		}
	}()

	log.Info("server started", slog.String("http_addr", addr), slog.String("grpc_addr", grpcAddr))

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown http server failed", slog.String("error", err.Error()))
	} else {
		log.Info("server shutdown gracefully")
	}
}
