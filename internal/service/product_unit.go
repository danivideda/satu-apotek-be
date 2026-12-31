package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type ProductUnit struct {
	productUnitRepo           repository.ProductUnitsRepository
	productRepo               repository.ProductsRepository
	productUnitConversionRepo repository.ProductUnitConversionsRepository
}

func NewProductUnit(puRepo repository.ProductUnitsRepository, productRepo repository.ProductsRepository, pucRepo repository.ProductUnitConversionsRepository) *ProductUnit {
	return &ProductUnit{puRepo, productRepo, pucRepo}
}

type ProductUnitOutput struct {
	ID         int64     `json:"id"`
	PharmacyID int64     `json:"pharmacy_id,omitempty"`
	Label      string    `json:"label"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (pu *ProductUnit) GetByID(ctx context.Context, pharmacyID, unitID int64) (*ProductUnitOutput, error) {
	productUnit, err := pu.productUnitRepo.GetByID(ctx, pharmacyID, unitID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%s: %w", "ProductUnit", err)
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

func (pu *ProductUnit) Create(ctx context.Context, pharmacyID int64, name, label string) (*ProductUnitOutput, error) {
	productUnit, err := pu.productUnitRepo.Create(ctx, pharmacyID, name, label)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%s: %w", "ProductUnit", err)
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

type ProductUnitUpdateInput struct {
	LabelDoUpdate bool
	Label         string
	NameDoUpdate  bool
	Name          string
	PharmacyID    int64
	UnitID        int64
}

func (pu *ProductUnit) Update(ctx context.Context, in ProductUnitUpdateInput) (*ProductUnitOutput, error) {
	updated, err := pu.productUnitRepo.Update(ctx, in.PharmacyID, in.UnitID, in.Name, in.Label, in.NameDoUpdate, in.LabelDoUpdate)
	if err != nil {
		return nil, err
	}
	return &ProductUnitOutput{
		ID:         updated.ID,
		PharmacyID: updated.PharmacyID,
		Label:      updated.Label,
		Name:       updated.Name,
		CreatedAt:  updated.CreatedAt.Time,
		UpdatedAt:  updated.UpdatedAt.Time,
	}, nil
}

type ProductUnitDeleteOutput struct {
	Name            string
	Label           string
	TotalProduct    int64
	TotalConversion int64
}

func (pu *ProductUnit) Delete(ctx context.Context, pharmacyID, unitID int64) (*ProductUnitDeleteOutput, error) {
	err := pu.productUnitRepo.Delete(ctx, pharmacyID, unitID)
	var output ProductUnitDeleteOutput
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrForeignKeyViolation):
			totalProduct, err2 := pu.productRepo.GetTotalByUnitID(ctx, unitID)
			if err2 != nil {
				return nil, fmt.Errorf("%w: %w", err2, err)
			}

			unit, err2 := pu.productUnitRepo.GetByID(ctx, pharmacyID, unitID)
			if err2 != nil {
				return nil, fmt.Errorf("%w: %w", err2, err)
			}

			totalConversion, err2 := pu.productUnitConversionRepo.GetTotalByUnitID(ctx, unitID)
			if err2 != nil {
				return nil, fmt.Errorf("%w: %w", err2, err)
			}

			output = ProductUnitDeleteOutput{
				Name:            unit.Name,
				Label:           unit.Label,
				TotalProduct:    *totalProduct,
				TotalConversion: *totalConversion,
			}
			return &output, err
		case errors.Is(err, repository.ErrNotFound):
			return nil, err
		default:
			return nil, err
		}
	}

	return nil, nil
}
