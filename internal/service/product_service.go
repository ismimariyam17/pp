package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/domain"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/middleware"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/repository"
	"github.com/google/uuid"
)

type ProductServiceInterface interface {
	Create(ctx context.Context, req CreateProductRequest) (domain.Product, error)
	GetAll(ctx context.Context) ([]domain.Product, error)
	GetByID(ctx context.Context, id string) (domain.Product, error)
	Update(ctx context.Context, id string, req UpdateProductRequest) (domain.Product, error)
	Delete(ctx context.Context, id string) error
	GetUploadURL(ctx context.Context, id string) (string, error)
}

// DTOs
type CreateProductRequest struct {
	Name        string
	Description string
	Price       float64
	Quantity    int
	Unit        string
}

type UpdateProductRequest struct {
	Name        string
	Description string
	Price       float64
	Quantity    int
	Unit        string
}

type productService struct {
	productRepo repository.ProductRepositoryInterface
}

func NewProductService(repo repository.ProductRepositoryInterface) ProductServiceInterface {
	return &productService{
		productRepo: repo,
	}
}

func (s *productService) Create(ctx context.Context, req CreateProductRequest) (domain.Product, error) {
	newProduct := domain.Product{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quantity:    req.Quantity,
		Unit:        req.Unit,
	}

	return s.productRepo.Create(ctx, newProduct)
}

func (s *productService) GetAll(ctx context.Context) ([]domain.Product, error) {
	middleware.HandleLog("Service: Mengambil semua produk")
	return s.productRepo.GetAll(ctx)
}

func (s *productService) GetByID(ctx context.Context, id string) (domain.Product, error) {
	middleware.HandleLog("Service: Meminta produk dengan ID " + id)
	return s.productRepo.GetByID(ctx, id)
}

func (s *productService) Update(ctx context.Context, id string, req UpdateProductRequest) (domain.Product, error) {
	existingProduct, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}
	if existingProduct.ID == "" {
		return domain.Product{}, errors.New("produk tidak ditemukan")
	}

	// Update logic
	if req.Name != "" { existingProduct.Name = req.Name }
	if req.Description != "" { existingProduct.Description = req.Description }
	if req.Price > 0 { existingProduct.Price = req.Price }
	if req.Quantity > 0 { existingProduct.Quantity = req.Quantity }
	if req.Unit != "" { existingProduct.Unit = req.Unit }

	return s.productRepo.Update(ctx, existingProduct)
}

func (s *productService) Delete(ctx context.Context, id string) error {
	middleware.HandleLog("Service: Menghapus produk dengan ID " + id)
	return s.productRepo.Delete(ctx, id)
}

func (s *productService) GetUploadURL(ctx context.Context, id string) (string, error) {
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	
	fakeUrl := fmt.Sprintf("https://api.storage.com/upload/products/%s", id)
	return fakeUrl, nil
}