package service

import (
	"context"
	"errors"
	"strings"

	"go-shop/internal/model"
	"go-shop/internal/repository"
)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

type CreateProductInput struct {
	Name        string
	Description string
	Price       float64
	Stock       int
}

func (s *ProductService) Create(ctx context.Context, input CreateProductInput) (int64, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		return 0, errors.New("name is required")
	}
	if input.Price < 0 {
		return 0, errors.New("price must be >= 0")
	}
	if input.Stock < 0 {
		return 0, errors.New("stock must be >= 0")
	}

	product := &model.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	}

	return s.productRepo.Create(ctx, product)
}

func (s *ProductService) List(ctx context.Context) ([]model.Product, error) {
	return s.productRepo.List(ctx)
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	if id <= 0 {
		return nil, errors.New("invalid product id")
	}

	return s.productRepo.GetByID(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, id int64, input CreateProductInput) error {
	if id <= 0 {
		return errors.New("invalid id")
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		return errors.New("name is required")
	}
	if input.Price < 0 {
		return errors.New("price must be >= 0")
	}
	if input.Stock < 0 {
		return errors.New("stock must be >= 0")
	}

	product := &model.Product{
		ID:          id,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	}

	return s.productRepo.Update(ctx, product)
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid id")
	}

	return s.productRepo.Delete(ctx, id)
}
