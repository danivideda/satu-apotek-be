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
