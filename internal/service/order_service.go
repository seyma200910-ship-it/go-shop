package service

import (
	"context"
	"errors"

	"go-shop/internal/model"
	"go-shop/internal/notification"
	"go-shop/internal/repository"

	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
	notifier    *notification.WorkerPool
}

func NewOrderService(
	orderRepo *repository.OrderRepository,
	productRepo *repository.ProductRepository,
	notifier *notification.WorkerPool,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		notifier:    notifier,
	}
}

type CreateOrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type CreateOrderInput struct {
	UserID int64
	Items  []CreateOrderItemInput
}

func (s *OrderService) Create(ctx context.Context, input CreateOrderInput) (int64, error) {
	if input.UserID <= 0 {
		return 0, errors.New("invalid user id")
	}
	if len(input.Items) == 0 {
		return 0, errors.New("order items are required")
	}

	type preparedItem struct {
		ProductID int64
		Quantity  int
		Price     float64
	}

	prepared := make([]preparedItem, 0, len(input.Items))
	var totalAmount float64

	for _, item := range input.Items {
		if item.ProductID <= 0 {
			return 0, errors.New("invalid product id")
		}
		if item.Quantity <= 0 {
			return 0, errors.New("quantity must be > 0")
		}

		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return 0, err
		}
		if product == nil {
			return 0, errors.New("product not found")
		}
		if product.Stock < item.Quantity {
			return 0, errors.New("not enough stock")
		}

		prepared = append(prepared, preparedItem{
			ProductID: product.ID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})

		totalAmount += product.Price * float64(item.Quantity)
	}

	tx, err := s.orderRepo.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	order := &model.Order{
		UserID:      input.UserID,
		Status:      "pending",
		TotalAmount: totalAmount,
	}

	orderID, err := s.orderRepo.CreateTx(ctx, tx, order)
	if err != nil {
		return 0, err
	}

	for _, item := range prepared {
		orderItem := &model.OrderItem{
			OrderID:   orderID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}

		if err := s.orderRepo.CreateItemTx(ctx, tx, orderItem); err != nil {
			return 0, err
		}

		if err := s.productRepo.DecreaseStockTx(ctx, tx, item.ProductID, item.Quantity); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, errors.New("not enough stock")
			}
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	if s.notifier != nil {
		s.notifier.Enqueue(notification.Job{
			OrderID: orderID,
			UserID:  input.UserID,
			Message: "your order was created",
		})
	}

	return orderID, nil

}

func (s *OrderService) ListByUserID(ctx context.Context, userID int64) ([]model.Order, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user id")
	}

	return s.orderRepo.ListByUserID(ctx, userID)
}
