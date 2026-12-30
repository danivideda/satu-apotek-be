package repository

import (
	"context"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
)

type productUnitsRepo struct {
	queries *dbsqlc.Queries
}

func (r *productUnitsRepo) GetByPharmacyID(ctx context.Context, pharmacyID int64) (*[]dbsqlc.ProductUnit, error) {
	productUnits, err := r.queries.ProductUnitsGetByPharmacyID(ctx, pharmacyID)
	if err != nil {
		if isNotFoundError(err) {
			emptyArr := make([]dbsqlc.ProductUnit, 0)
			return &emptyArr, nil
		}
		return nil, err
	}

	return &productUnits, nil
}

func (r *productUnitsRepo) GetByID(ctx context.Context, id int64) (*dbsqlc.ProductUnit, error) {
	productUnit, err := r.queries.ProductUnitsGetByID(ctx, id)
	if err != nil {
		if isNotFoundError(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &productUnit, err
}

func (r *productUnitsRepo) Create(ctx context.Context, pharmacyID int64, name, label string) (*dbsqlc.ProductUnit, error) {
	productUnit, err := r.queries.ProductUnitsCreate(ctx, dbsqlc.ProductUnitsCreateParams{
		PharmacyID: pharmacyID,
		Name:       name,
		Label:      label,
	})
	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicateValue
		}
		return nil, err
	}

	return &productUnit, nil
}

func (r *productUnitsRepo) Delete(ctx context.Context, unitID, pharmacyID int64) error {
	n, err := r.queries.ProductUnitsDelete(ctx, dbsqlc.ProductUnitsDeleteParams{
		UnitID:     unitID,
		PharmacyID: pharmacyID,
	})
	switch {
	case isForeignKeyError(err):
		return WriteError("product_units", ErrForeignKeyViolation)
	case n == 0:
		return WriteError("product_units", ErrNotFound)
	default:
		return nil
	}
}

func (r *productUnitsRepo) Update(ctx context.Context, ID, pharmacyID int64, name, label string, nameDoUpdate, labelDoUpdate bool) (*dbsqlc.ProductUnit, error) {
	updated, err := r.queries.ProductUnitsUpdate(ctx, dbsqlc.ProductUnitsUpdateParams{
		PharmacyID:    pharmacyID,
		LabelDoUpdate: labelDoUpdate,
		Label:         label,
		NameDoUpdate:  nameDoUpdate,
		Name:          name,
	})
	if err != nil {
		switch {
		case isNotFoundError(err):
			return nil, ErrNotFound
		case isDuplicateError(err):
			return nil, ErrDuplicateValue
		default:
			return nil, err
		}
	}

	return &updated, nil
}
