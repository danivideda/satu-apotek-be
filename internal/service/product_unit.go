package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type ProductUnit struct {
	productUnitRepo repository.ProductUnitsRepository
}

func NewProductUnit(productUnitRepo repository.ProductUnitsRepository) *ProductUnit {
	return &ProductUnit{productUnitRepo}
}

type ProductUnitOutput struct {
	ID         int64     `json:"id"`
	PharmacyID int64     `json:"pharmacy_id,omitempty"`
	Label      string    `json:"label"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (pu *ProductUnit) GetByID(ctx context.Context, unitID int64) (*ProductUnitOutput, error) {
	productUnit, err := pu.productUnitRepo.GetByID(ctx, unitID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: %w", err, ErrProductUnitNotFound)
		}
		return nil, err
	}

	return &ProductUnitOutput{
		ID:         productUnit.ID,
		PharmacyID: productUnit.PharmacyID,
		Label:      productUnit.Label,
		Name:       productUnit.Name,
		CreatedAt:  productUnit.CreatedAt.Time,
		UpdatedAt:  productUnit.UpdatedAt.Time,
	}, nil
}
