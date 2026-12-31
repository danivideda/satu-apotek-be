package repository

import (
	"context"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	Owners           OwnersRepository
	Users            UsersRepository
	OwnerSessions    OwnerSessionsRepository
	UserSessions     UserSessionsRepository
	PharmacySessions PharmacySessionsRepository
	Pharmacies       PharmaciesRepository

	Products               ProductsRepository
	ProductUnits           ProductUnitsRepository
	ProductUnitConversions ProductUnitConversionsRepository

	CacheStore *CacheStore
}

type OwnersRepository interface {
	GetByID(ctx context.Context, id int64) (*dbsqlc.Owner, error)
	Create(ctx context.Context, username, email, passwordHash string) (ownerID int64, err error)
	GetByUsername(ctx context.Context, username string) (*dbsqlc.GetOwnerByUsernameRow, error)
	GetByEmail(ctx context.Context, email string) (*dbsqlc.GetOwnerByEmailRow, error)
}

type UsersRepository interface {
	Create(ctx context.Context, username, passwordHash string, pharmacyID int64) (*dbsqlc.User, error)
	GetByID(ctx context.Context, id int64) (*dbsqlc.User, error)
	GetByUsername(ctx context.Context, username string) (*dbsqlc.GetUserByUsernameRow, error)
	GetByPharmacyID(ctx context.Context, pharmacyID int64) (*[]dbsqlc.GetUserByPharmacyIDRow, error)
}

type OwnerSessionsRepository interface {
	Create(ctx context.Context, ownerID int64, exp time.Time) (*dbsqlc.OwnerSession, error)
	Update(ctx context.Context, sessionID string, exp time.Time) (*dbsqlc.OwnerSession, error)
	Get(ctx context.Context, sessionID string) (*dbsqlc.OwnerSession, error)
	Delete(ctx context.Context, sessionID string) (*dbsqlc.OwnerSession, error)
	DeleteExpired(ctx context.Context) (*[]dbsqlc.OwnerSession, error)
}

type UserSessionsRepository interface {
	Create(ctx context.Context, userID int64, exp time.Time) (*dbsqlc.UserSession, error)
	Update(ctx context.Context, sessionID string, exp time.Time) (*dbsqlc.UserSession, error)
	Get(ctx context.Context, sessionID string) (*dbsqlc.UserSession, error)
	Delete(ctx context.Context, sessionID string) (*dbsqlc.UserSession, error)
	DeleteExpired(ctx context.Context) (*[]dbsqlc.UserSession, error)
}

type PharmacySessionsRepository interface {
	Create(ctx context.Context, pharmacyID int64, exp time.Time) (*dbsqlc.PharmacySession, error)
	Update(ctx context.Context, sessionID string, exp time.Time) (*dbsqlc.PharmacySession, error)
	Get(ctx context.Context, sessionID string) (*dbsqlc.PharmacySession, error)
	Delete(ctx context.Context, sessionID string) (*dbsqlc.PharmacySession, error)
	DeleteExpired(ctx context.Context) (*[]dbsqlc.PharmacySession, error)
}

type PharmaciesRepository interface {
	GetByIDForOwner(ctx context.Context, pharmacyID, ownerID int64) (*dbsqlc.Pharmacy, error)
	GetByID(ctx context.Context, pharmacyID int64) (*dbsqlc.Pharmacy, error)
	GetByAppIDForOwner(ctx context.Context, appID string, ownerID int64) (*dbsqlc.Pharmacy, error)
	GetCodeByCode(ctx context.Context, code string) (*dbsqlc.PharmacyCode, error)
	GetByOwnerID(ctx context.Context, ownerID int64) (*[]dbsqlc.Pharmacy, error)
	Create(ctx context.Context, ownerID int64, name string) (*dbsqlc.Pharmacy, error)
	UpsertCode(ctx context.Context, apotekID int64, code string) (*dbsqlc.PharmacyCode, error)
	GetCodeByID(ctx context.Context, apotekID int64) (*dbsqlc.PharmacyCode, error)
	DeleteExpiredCode(ctx context.Context) (*[]dbsqlc.PharmacyCode, error)
	DeleteCode(ctx context.Context, code string) (*dbsqlc.PharmacyCode, error)
}

type ProductsRepository interface {
	GetByID(ctx context.Context, productID int64) (*dbsqlc.ProductsGetByIDRow, error)
	GetByPharmacyID(ctx context.Context, pharmacyID int64, offset, limit int32) (*[]dbsqlc.ProductsGetByPharmacyIDRow, error)
	GetTotalByPharmacyID(ctx context.Context, pharmacyID int64) (*int64, error)
	GetTotalByUnitID(ctx context.Context, unitID int64) (*int64, error)
	Create(ctx context.Context, in CreateProductInput) (*dbsqlc.Product, error)

	CreateCategory(ctx context.Context, pharmacyID int64, code, name string) (*dbsqlc.ProductCategory, error)
}

type ProductUnitsRepository interface {
	GetByPharmacyID(ctx context.Context, pharmacyID int64) (*[]dbsqlc.ProductUnit, error)
	GetByID(ctx context.Context, pharmacyID, id int64) (*dbsqlc.ProductUnit, error)
	Create(ctx context.Context, pharmacyID int64, name, label string) (*dbsqlc.ProductUnit, error)
	Update(ctx context.Context, pharmacyID, id int64, name, label string, nameDoUpdate, labelDoUpdate bool) (*dbsqlc.ProductUnit, error)
	Delete(ctx context.Context, pharmacyID, id int64) error
}

type ProductUnitConversionsRepository interface {
	CreateForProductID(ctx context.Context, productID, unitID int64, quantityInBaseUnit int32) (*dbsqlc.ProductUnitConversion, error)
	GetTotalByUnitID(ctx context.Context, unitID int64) (*int64, error)
}

func New(db *pgxpool.Pool, cs *CacheStore) Repository {
	q := dbsqlc.New(db)

	return Repository{
		Owners:     &ownersRepo{db: db, queries: q},
		Pharmacies: &pharmaciesRepo{db: db, queries: q},
		Users:      &usersRepo{queries: q},

		OwnerSessions:    &ownerSessionsRepo{queries: q},
		PharmacySessions: &pharmacySessionsRepo{queries: q},
		UserSessions:     &userSessionsRepo{queries: q},

		Products:               &productsRepo{queries: q},
		ProductUnits:           &productUnitRepo{queries: q},
		ProductUnitConversions: &productUnitConversionsRepo{queries: q},

		CacheStore: cs,
	}
}
