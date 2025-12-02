package repository

import (
	"context"
	"errors"

	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/domain"
	"gorm.io/gorm"
)

type ProductRepositoryInterface interface {
	Create(ctx context.Context, product domain.Product) (domain.Product, error)
	GetAll(ctx context.Context) ([]domain.Product, error)
	GetByID(ctx context.Context, id string) (domain.Product, error)
	Update(ctx context.Context, product domain.Product) (domain.Product, error)
	Delete(ctx context.Context, id string) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &productRepository{
		db: db,
	}
}

func (r *productRepository) Create(ctx context.Context, product domain.Product) (domain.Product, error) {
	result := r.db.WithContext(ctx).Create(&product)
	if result.Error != nil {
		return domain.Product{}, result.Error
	}
	return product, nil
}

func (r *productRepository) GetAll(ctx context.Context) ([]domain.Product, error) {
	var products []domain.Product
	result := r.db.WithContext(ctx).Find(&products)
	return products, result.Error
}

func (r *productRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	var product domain.Product
	result := r.db.WithContext(ctx).First(&product, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return domain.Product{}, result.Error
		}
	}
	return product, nil
}

func (r *productRepository) Update(ctx context.Context, product domain.Product) (domain.Product, error) {
	result := r.db.WithContext(ctx).Save(&product)
	if result.Error != nil {
		return domain.Product{}, result.Error
	}
	return product, nil
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&domain.Product{}, "id = ?", id)
	return result.Error
}