package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type Product struct {
	productsRepo               repository.ProductsRepository
	productUnitsRepo           repository.ProductUnitsRepository
	productUnitConversionsRepo repository.ProductUnitConversionsRepository
}

func NewProduct(productsRepo repository.ProductsRepository, productUnitsRepo repository.ProductUnitsRepository, productUnitConversionsRepo repository.ProductUnitConversionsRepository) *Product {
	return &Product{productsRepo, productUnitsRepo, productUnitConversionsRepo}
}

type ProductDetail struct {
	*dbsqlc.ProductsGetByIDRow
}

func (p *Product) GetByID(ctx context.Context, productID int64) (*ProductDetail, error) {
	product, err := p.productsRepo.GetByID(ctx, productID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, fmt.Errorf("%w: %w", err, ErrProductNotFound)
		}
		return nil, err
	}

	productDetail := ProductDetail{product}
	return &productDetail, nil
}

type ProductItem struct {
	ID            int64         `json:"id"`
	Name          string        `json:"name"`
	Sku           string        `json:"sku"`
	Barcode       string        `json:"barcode"`
	MinStock      int32         `json:"min_stock"`
	BaseSellPrice string        `json:"base_sell_price"`
	IsActive      bool          `json:"is_active"`
	Category      *CategoryItem `json:"category"`
	BaseUnit      *BaseUnitItem `json:"base_unit"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type CategoryItem struct {
	ID   int64  `json:"id,omitempty"`
	Code string `json:"code,omitempty"`
	Name string `json:"name,omitempty"`
}
type BaseUnitItem struct {
	ID    int64  `json:"id,omitempty"`
	Label string `json:"label,omitempty"`
	Name  string `json:"name,omitempty"`
}

func (p *Product) GetAllByPharmacyID(ctx context.Context, pharmacyID int64, page, size int) (*[]ProductItem, *int64, error) {
	offset := int32((page - 1) * size)
	limit := int32(size)
	products, err := p.productsRepo.GetByPharmacyID(ctx, pharmacyID, offset, limit)
	if err != nil {
		return nil, nil, err
	}

	var productList []ProductItem
	for _, item := range *products {
		productItem := ProductItem{
			ID:            item.Product.ID,
			Name:          item.Product.Name,
			Sku:           item.Product.Sku,
			Barcode:       item.Product.Barcode,
			MinStock:      item.Product.MinStock,
			BaseSellPrice: numericToString(item.Product.BaseSellPrice),
			IsActive:      item.Product.IsActive,
			// Category:      &CategoryItem{},
			// BaseUnit:      &BaseUnitItem{},
			CreatedAt: item.Product.CreatedAt.Time,
			UpdatedAt: item.Product.UpdatedAt.Time,
		}

		if item.Product.CategoryID.Valid {
			productItem.Category = &CategoryItem{
				ID:   item.Product.CategoryID.Int64,
				Code: item.CategoryCode.String,
				Name: item.CategoryName.String,
			}
		}

		if item.Product.BaseUnitID.Valid {
			productItem.BaseUnit = &BaseUnitItem{
				ID:    item.Product.BaseUnitID.Int64,
				Label: item.UnitLabel.String,
				Name:  item.UnitName.String,
			}
		}

		productList = append(productList, productItem)
	}

	total, err := p.productsRepo.GetTotalByPharmacyID(ctx, pharmacyID)
	if err != nil {
		return nil, nil, err
	}

	return &productList, total, nil
}

type CreateProductInput struct {
	PharmacyID    int64
	Name          string
	SKU           string
	Barcode       string
	CategoryID    *int64
	BaseUnitID    *int64
	MinStock      int32
	BaseSellPrice *string
	IsActive      bool
}

func (p *Product) Create(ctx context.Context, in CreateProductInput) (*dbsqlc.Product, error) {
	product, err := p.productsRepo.Create(ctx, repository.CreateProductInput{
		PharmacyID:    in.PharmacyID,
		Name:          in.Name,
		SKU:           in.SKU,
		Barcode:       in.Barcode,
		CategoryID:    in.CategoryID,
		BaseUnitID:    in.BaseUnitID,
		MinStock:      in.MinStock,
		BaseSellPrice: in.BaseSellPrice,
		IsActive:      in.IsActive,
	})

	return product, err
}

func (p *Product) GetAllUnitByPharmacyID(ctx context.Context, pharmacyID int64) (*[]dbsqlc.ProductUnit, error) {
	productUnits, err := p.productUnitsRepo.GetByPharmacyID(ctx, pharmacyID)
	return productUnits, err
}

func (p *Product) CreateUnitForPharmacyID(ctx context.Context, pharmacyID int64, name, label string) (*dbsqlc.ProductUnit, error) {
	productUnit, err := p.productUnitsRepo.Create(ctx, pharmacyID, name, label)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%w: %w", ErrCreateItem, err)
		}
		return nil, err
	}
	return productUnit, nil
}

func (p *Product) DeleteUnitByUnitIDAndPharmacyID(ctx context.Context, unitID, pharmacyID int64) error {
	err := p.productUnitsRepo.Delete(ctx, unitID, pharmacyID)
	return err
}

type CreateUnitConversionInput struct {
	ProductID          int64 `json:"product_id" validate:"required,number"`
	UnitID             int64 `json:"unit_id" validate:"required,number"`
	QuantityInBaseUnit int32 `json:"quantity_in_base_unit" validate:"required,number"`
}

func (p *Product) CreateUnitConversionForProductID(ctx context.Context, input CreateUnitConversionInput) (*dbsqlc.ProductUnitConversion, error) {
	productUnitConversions, err := p.productUnitConversionsRepo.CreateForProductID(ctx, input.ProductID, input.UnitID, input.QuantityInBaseUnit)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%w: %w", ErrCreateItem, err)
		}
		return nil, err
	}

	return productUnitConversions, nil
}

type CreateCategoryInput struct {
	PharmacyID int64
	Code       string
	Name       string
}

type CreateCategoryOutput struct {
	ID         int64
	PharmacyID int64
	Code       string
	Name       string
}

func (p *Product) CreateCategory(ctx context.Context, in CreateCategoryInput) (*CreateCategoryOutput, error) {
	category, err := p.productsRepo.CreateCategory(ctx, in.PharmacyID, in.Code, in.Name)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%w: %w", ErrCreateItem, err)
		}
	}
	categoryOutput := CreateCategoryOutput{ID: category.ID, PharmacyID: category.PharmacyID, Code: category.Code, Name: category.Name}

	return &categoryOutput, nil
}
