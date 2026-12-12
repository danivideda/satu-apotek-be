package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type Pharmacy struct {
	pharmaciesRepo repository.PharmaciesRepository
}

func NewPharmacy(pharmaciesRepo repository.PharmaciesRepository) *Pharmacy {
	return &Pharmacy{pharmaciesRepo}
}

type PharmacyOutput struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	Name      string    `json:"name"`
	AppID     string    `json:"app_id"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (p *Pharmacy) GetByAppIDForOwner(ctx context.Context, appID string, ownerID int64) (*PharmacyOutput, error) {
	pharmacy, err := p.pharmaciesRepo.GetByAppIDForOwner(ctx, appID, ownerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: %w", err, ErrAppIDNotFound)
		}
		return nil, err
	}
	return &PharmacyOutput{
		ID:        pharmacy.ID,
		Name:      pharmacy.Name,
		AppID:     pharmacy.AppID,
		Address:   pharmacy.Address,
		OwnerID:   ownerID,
		CreatedAt: pharmacy.CreatedAt.Time,
		UpdatedAt: pharmacy.UpdatedAt.Time,
	}, nil
}
