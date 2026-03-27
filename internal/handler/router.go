package handler

import (
	"net/http"

	"go-shop/internal/config"
	"go-shop/internal/middleware"
	"go-shop/internal/notification"
	"go-shop/internal/repository"
	"go-shop/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(db *pgxpool.Pool, cfg *config.Config, notifier *notification.WorkerPool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", HealthHandler(db))

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := NewAuthHandler(authService)

	mux.HandleFunc("/auth/register", authHandler.Register)
	mux.HandleFunc("/auth/login", authHandler.Login)

	mux.Handle("/profile", middleware.Auth(cfg.JWTSecret)(http.HandlerFunc(ProfileHandler)))

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := NewProductHandler(productService)

	mux.Handle("/products", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productHandler.List(w, r)

		case http.MethodPost:
			middleware.Auth(cfg.JWTSecret)(
				middleware.AdminOnly(http.HandlerFunc(productHandler.Create)),
			).ServeHTTP(w, r)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	mux.Handle("/products/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case http.MethodGet:
			productHandler.GetByID(w, r)

		case http.MethodPut:
			middleware.Auth(cfg.JWTSecret)(
				middleware.AdminOnly(http.HandlerFunc(productHandler.Update)),
			).ServeHTTP(w, r)

		case http.MethodDelete:
			middleware.Auth(cfg.JWTSecret)(
				middleware.AdminOnly(http.HandlerFunc(productHandler.Delete)),
			).ServeHTTP(w, r)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, productRepo, notifier)
	orderHandler := NewOrderHandler(orderService)

	mux.Handle("/orders", middleware.Auth(cfg.JWTSecret)(http.HandlerFunc(orderHandler.Create)))
	mux.Handle("/orders/my", middleware.Auth(cfg.JWTSecret)(http.HandlerFunc(orderHandler.MyOrders)))

	return middleware.Logging(mux)
}
