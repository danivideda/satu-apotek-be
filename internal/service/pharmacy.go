package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type Pharmacy struct {
	pharmaciesRepo repository.PharmaciesRepository
}

func NewPharmacy(pharmaciesRepo repository.PharmaciesRepository) *Pharmacy {
	return &Pharmacy{pharmaciesRepo}
}

type GetByAppIDForOwnerOutput struct {
	ID      int64
	Name    string
	AppID   string
	Address string
}

func (p *Pharmacy) GetByAppIDForOwner(ctx context.Context, appID string, ownerID int64) (*GetByAppIDForOwnerOutput, error) {
	pharmacy, err := p.pharmaciesRepo.GetByAppIDForOwner(ctx, appID, ownerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: %w", err, ErrAppIDNotFound)
		}
		return nil, err
	}
	return &GetByAppIDForOwnerOutput{
		ID:      pharmacy.ID,
		Name:    pharmacy.Name,
		AppID:   pharmacy.AppID,
		Address: pharmacy.Address,
	}, nil
}
