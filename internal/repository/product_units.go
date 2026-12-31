package repository

import (
	"context"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
)

type productUnitRepo struct {
	queries *dbsqlc.Queries
}

func (r *productUnitRepo) GetByPharmacyID(ctx context.Context, pharmacyID int64) (*[]dbsqlc.ProductUnit, error) {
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

func (r *productUnitRepo) GetByID(ctx context.Context, pharmacyID, id int64) (*dbsqlc.ProductUnit, error) {
	productUnit, err := r.queries.ProductUnitsGetByID(ctx, dbsqlc.ProductUnitsGetByIDParams{
		PharmacyID: pharmacyID,
		ID:         id,
	})
	if err != nil {
		if isNotFoundError(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &productUnit, err
}

func (r *productUnitRepo) Create(ctx context.Context, pharmacyID int64, name, label string) (*dbsqlc.ProductUnit, error) {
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

func (r *productUnitRepo) Delete(ctx context.Context, pharmacyID, id int64) error {
	n, err := r.queries.ProductUnitsDelete(ctx, dbsqlc.ProductUnitsDeleteParams{
		UnitID:     id,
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

func (r *productUnitRepo) Update(ctx context.Context, pharmacyID, id int64, name, label string, nameDoUpdate, labelDoUpdate bool) (*dbsqlc.ProductUnit, error) {
	updated, err := r.queries.ProductUnitsUpdate(ctx, dbsqlc.ProductUnitsUpdateParams{
		UnitID: id,
		Label:  label,
		Name:   name,

		PharmacyID:    pharmacyID,
		NameDoUpdate:  nameDoUpdate,
		LabelDoUpdate: labelDoUpdate,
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
