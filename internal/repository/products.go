package repository

import (
	"context"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type productsRepo struct {
	queries *dbsqlc.Queries
}

func (r *productsRepo) GetByID(ctx context.Context, productID int64) (*dbsqlc.ProductsGetByIDRow, error) {
	product, err := r.queries.ProductsGetByID(ctx, productID)
	if err != nil {
		if isNotFoundError(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &product, nil
}

func (r *productsRepo) GetByPharmacyID(ctx context.Context, pharmacyID int64, offset, limit int32) (*[]dbsqlc.ProductsGetByPharmacyIDRow, error) {
	products, err := r.queries.ProductsGetByPharmacyID(ctx, dbsqlc.ProductsGetByPharmacyIDParams{
		PharmacyID: pharmacyID,
		Offset:     offset,
		Limit:      limit,
	})
	if err != nil {
		if isNotFoundError(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &products, nil
}

func (r *productsRepo) GetTotalByPharmacyID(ctx context.Context, pharmacyID int64) (*int64, error) {
	count, err := r.queries.ProductsGetTotalByPharmacyID(ctx, pharmacyID)
	if err != nil {
		return nil, err
	}
	return &count, nil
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

func (r *productsRepo) Create(ctx context.Context, in CreateProductInput) (*dbsqlc.Product, error) {
	params := dbsqlc.ProductsCreateParams{
		PharmacyID: in.PharmacyID,
		Name:       in.Name,
		Sku:        in.SKU,
		Barcode:    in.Barcode,
		MinStock:   in.MinStock,
		IsActive:   in.IsActive,
	}

	if in.CategoryID != nil {
		params.CategoryID = pgtype.Int8{Int64: *in.CategoryID, Valid: true}
	}
	if in.BaseUnitID != nil {
		params.BaseUnitID = pgtype.Int8{Int64: *in.BaseUnitID, Valid: true}
	}
	if in.BaseSellPrice != nil {
		var n pgtype.Numeric
		if err := n.Scan(*in.BaseSellPrice); err != nil {
			return nil, err
		}
		params.BaseSellPrice = n
	}

	product, err := r.queries.ProductsCreate(ctx, params)
	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicateValue
		}
		return nil, err
	}

	return &product, nil
}

func (r *productsRepo) CreateCategory(ctx context.Context, pharmacyID int64, code, name string) (*dbsqlc.ProductCategory, error) {
	cateogry, err := r.queries.ProductCategoriesCreate(ctx, dbsqlc.ProductCategoriesCreateParams{
		PharmacyID: pharmacyID,
		Code:       code,
		Name:       name,
	})
	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicateValue
		}
		return nil, err
	}

	return &cateogry, nil
}

func (r *productsRepo) GetTotalByUnitID(ctx context.Context, unitID int64) (*int64, error) {
	total, err := r.queries.ProductsGetTotalByUnitID(ctx, pgtype.Int8{
		Int64: unitID,
		Valid: true,
	})
	if err != nil {
		return nil, err
	}
	return &total, nil
}
