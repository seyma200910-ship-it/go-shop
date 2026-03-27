package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"go-shop/internal/config"
	"go-shop/internal/handler"
	"go-shop/internal/notification"
	"go-shop/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := storage.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	notifier := notification.NewWorkerPool(100)
	notifier.Start(ctx, 3)
	defer notifier.Shutdown()

	router := handler.NewRouter(db, cfg, notifier)

	log.Println("server started on port", cfg.HTTPPort)

	server := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}

	go func() {
		<-ctx.Done()
		log.Println("shutting down server")
		_ = server.Shutdown(context.Background())
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
