package repository

import (
	"context"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
)

type productUnitConversionsRepo struct {
	queries *dbsqlc.Queries
}

func (r *productUnitConversionsRepo) CreateForProductID(ctx context.Context, productID, unitID int64, quantityInBaseUnit int32) (*dbsqlc.ProductUnitConversion, error) {
	productUnitConversions, err := r.queries.ProductUnitConversionsCreate(ctx, dbsqlc.ProductUnitConversionsCreateParams{
		ProductID:          productID,
		UnitID:             unitID,
		QuantityInBaseUnit: quantityInBaseUnit,
	})
	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicateValue
		}
		return nil, err
	}

	return &productUnitConversions, nil
}

func (r *productUnitConversionsRepo) GetTotalByUnitID(ctx context.Context, unitID int64) (*int64, error) {
	total, err := r.queries.ProductUnitConversionsGetTotalByUnitID(ctx, unitID)
	if err != nil {
		return nil, err
	}
	return &total, nil
}
