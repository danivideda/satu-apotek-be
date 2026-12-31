package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/danivideda/satu-apotek-be/internal/config"
	"github.com/danivideda/satu-apotek-be/internal/db"
	"github.com/danivideda/satu-apotek-be/internal/dbsqlc"
	"github.com/danivideda/satu-apotek-be/internal/repository"
	"github.com/danivideda/satu-apotek-be/internal/service"
)

func main() {
	cfg := config.Load()
	conn, err := db.NewPostgres(cfg.DB.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	log.Println("Database connection pool established")

	ctx := context.Background()
	c, err := repository.NewCacheStore()
	if err != nil {
		log.Fatal(err)
	}
	q := dbsqlc.New(conn)
	r := repository.New(conn, c)

	sessionSvc := service.NewSession(cfg.Auth, c, r.OwnerSessions, r.UserSessions, r.PharmacySessions, r.Users, r.Pharmacies)
	authSvc := service.NewAuth(r.Owners, r.Users, r.Pharmacies, sessionSvc)
	pharmacySvc := service.NewPharmacy(r.Pharmacies)
	userSvc := service.NewUser(r.Users, pharmacySvc)
	productSvc := service.NewProduct(r.Products, r.ProductUnits, r.ProductUnitConversions)
	productUnitSvc := service.NewProductUnit(r.ProductUnits, r.Products, r.ProductUnitConversions)

	// Set Sqids config
	if err := q.SqidsConfigSet(ctx, cfg.SqidsConfig.Alphabets); err != nil {
		log.Fatalf("fail to set sqids config: %s", err)
	}

	// Seed owners
	owners := seedOwner(ctx, authSvc)
	fmt.Println(owners)

	// Seed pharmacies
	pharmacies := seedPharmacy(ctx, owners, r.Pharmacies)

	// Seed users
	users := seedUsers(ctx, userSvc, pharmacies)
	fmt.Println(len(users), "users seeded")

	// Seed product_categories
	categories := seedProductCateogries(ctx, productSvc, pharmacies)

	// Seed product_units
	units := seedProductUnits(ctx, productUnitSvc, pharmacies)

	// Seed products
	products := seedProducts(ctx, productSvc, pharmacies, categories, units)
	fmt.Println(len(products), "products seeded")

	// Seed product_unit_conversions
	conversions := seedProductUnitConversions(ctx, productSvc, products, units)
	fmt.Println(len(conversions), "unit conversions seeded")

	fmt.Println("Seed finished")
}

type ownerSeed struct {
	ID    int64
	Email string
}

func seedOwner(ctx context.Context, authSvc *service.Auth) []ownerSeed {
	seeds := [5][3]string{
		{"seed1", "seed1@gmail.com", "password123"},
		{"seed2", "seed2@gmail.com", "password123"},
		{"seed3", "seed3@gmail.com", "password123"},
		{"seed4", "seed4@gmail.com", "password123"},
		{"seed5", "seed5@gmail.com", "password123"},
	}

	result := make([]ownerSeed, 0, len(seeds))

	for _, item := range seeds {
		username := item[0]
		email := item[1]
		password := item[2]
		if err := authSvc.Owner.Register(ctx, username, email, password); err != nil {
			log.Fatal(err)
		}

		session, err := authSvc.Owner.Login(ctx, email, password)
		if err != nil {
			log.Fatal(err)
		}

		result = append(result, ownerSeed{ID: session.OwnerID, Email: email})
	}

	return result
}

type pharmacySeed struct {
	ID      int64
	OwnerID int64
	Name    string
	AppID   string
}

func seedPharmacy(ctx context.Context, owners []ownerSeed, pharmacyRepo repository.PharmaciesRepository) []pharmacySeed {
	const pharmaciesPerOwner = 5
	result := make([]pharmacySeed, 0, len(owners)*pharmaciesPerOwner)

	for idx, owner := range owners {
		start := idx * pharmaciesPerOwner
		end := start + pharmaciesPerOwner
		names := pharmacyNames[start:end]

		for _, name := range names {
			pharmacy, err := pharmacyRepo.Create(ctx, owner.ID, name)
			if err != nil {
				log.Fatal(err)
			}

			fmt.Println(pharmacy)

			result = append(result, pharmacySeed{
				ID:      pharmacy.ID,
				OwnerID: owner.ID,
				Name:    pharmacy.Name,
				AppID:   pharmacy.AppID,
			})
		}
	}

	return result
}

type userSeed struct {
	ID       int64
	Username string
}

func seedUsers(ctx context.Context, userSvc *service.User, pharmacySeed []pharmacySeed) []userSeed {
	var result []userSeed

	seeds := []struct {
		Username string
		Password string
	}{
		{"user1", "123456"},
		{"user2", "123456"},
		{"user3", "123456"},
		{"user4", "123456"},
		{"user5", "123456"},
	}

	for _, pharmacy := range pharmacySeed {
		for _, seed := range seeds {
			user, err := userSvc.Create(ctx, seed.Username, seed.Password, pharmacy.AppID, pharmacy.OwnerID)
			if err != nil {
				log.Fatal(err)
			}
			result = append(result, userSeed{ID: user.ID, Username: user.Username})
		}
	}

	return result
}

type productCategorySeed struct {
	ID         int64
	PharmacyID int64
	Code       string
	Name       string
}

func seedProductCateogries(ctx context.Context, productSvc *service.Product, pharmacies []pharmacySeed) []productCategorySeed {
	var result []productCategorySeed

	seeds := [][]string{
		{"OB", "OBAT BEBAS"},
		{"OK", "OBAT KERAS"},
		{"OBT", "OBAT BEBAS TERBATAS"},
	}

	for _, pharmacy := range pharmacies {
		for _, category := range seeds {
			pCategory, err := productSvc.CreateCategory(ctx, service.CreateCategoryInput{
				PharmacyID: pharmacy.ID,
				Code:       category[0],
				Name:       category[1],
			})
			if err != nil {
				log.Fatal(err)
			}

			result = append(result, productCategorySeed{
				ID:         pCategory.ID,
				PharmacyID: pCategory.PharmacyID,
				Code:       pCategory.Code,
				Name:       pCategory.Name,
			})
		}
	}

	return result
}

type productUnitSeed struct {
	ID         int64
	PharmacyID int64
	Name       string
	Label      string
	Type       UnitType
}

type UnitType string

const (
	UnitTypeLarge  UnitType = "unit-large"
	UnitTypeMedium UnitType = "unit-medium"
	UnitTypeSmall  UnitType = "unit-small"
)

func pickRandom(seeds [][]string, n int) [][]string {
	if n > len(seeds) {
		n = len(seeds)
	}

	shuffled := make([][]string, len(seeds))
	copy(shuffled, seeds)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:n]
}

func seedProductUnits(ctx context.Context, puSvc *service.ProductUnit, pharmacies []pharmacySeed) []productUnitSeed {
	// Small units (base / sell unit) — pick 4 random
	var smallUnitSeeds = [][]string{
		{"PCS", "Pcs"},
		{"TBL", "Tablet"},
		{"CAP", "Kapsul"},
		{"BTL", "Botol"},
		{"SCH", "Sachet"},
		{"AMP", "Ampul"},
		{"VIAL", "Vial"},
		{"TUBE", "Tube"},
		{"DROP", "Tetes"},
		{"SUPP", "Suppositoria"},
	}

	// Medium units — optional, useful for strip/pack conversions
	var mediumUnitSeeds = [][]string{
		{"STRIP", "Strip"},
		{"PACK", "Pack"},
		{"BLST", "Blister"},
		{"SACHET", "Sachet Pack"}, // if you want distinct from SCH
	}

	// Large units — pick 3 random
	var largeUnitSeeds = [][]string{
		{"BOX", "Box"},
		{"DUS", "Dus"},
		{"KRTN", "Karton"},
		{"KOLI", "Koli"},
		{"CRT", "Carton"},
	}

	var result []productUnitSeed

	for _, pharmacy := range pharmacies {
		smallUnits := pickRandom(smallUnitSeeds, 7)
		mediumUnits := pickRandom(mediumUnitSeeds, 3)
		largeUnits := pickRandom(largeUnitSeeds, 3)

		for _, unit := range smallUnits {
			pUnit, err := puSvc.Create(ctx, pharmacy.ID, unit[1], unit[0])
			if err != nil {
				log.Fatal(err)
			}

			result = append(result, productUnitSeed{
				ID:         pUnit.ID,
				PharmacyID: pUnit.PharmacyID,
				Name:       pUnit.Name,
				Label:      pUnit.Label,
				Type:       UnitTypeSmall,
			})
		}

		for _, unit := range mediumUnits {
			pUnit, err := puSvc.Create(ctx, pharmacy.ID, unit[1], unit[0])
			if err != nil {
				log.Fatal(err)
			}

			result = append(result, productUnitSeed{
				ID:         pUnit.ID,
				PharmacyID: pUnit.PharmacyID,
				Name:       pUnit.Name,
				Label:      pUnit.Label,
				Type:       UnitTypeMedium,
			})
		}

		for _, unit := range largeUnits {
			pUnit, err := puSvc.Create(ctx, pharmacy.ID, unit[1], unit[0])
			if err != nil {
				log.Fatal(err)
			}

			result = append(result, productUnitSeed{
				ID:         pUnit.ID,
				PharmacyID: pUnit.PharmacyID,
				Name:       pUnit.Name,
				Label:      pUnit.Label,
				Type:       UnitTypeLarge,
			})
		}
	}

	return result
}

type productSeed struct {
	ID int64
	service.CreateProductInput
}

func seedProducts(
	ctx context.Context,
	productSvc *service.Product,
	pharmacies []pharmacySeed,
	pc []productCategorySeed,
	pu []productUnitSeed,
) []productSeed {
	var result []productSeed

	for _, pharmacy := range pharmacies {
		// Filter categories & units belonging to this pharmacy
		var cats []productCategorySeed
		for _, c := range pc {
			if c.PharmacyID == pharmacy.ID {
				cats = append(cats, c)
			}
		}
		var units []productUnitSeed
		for _, u := range pu {
			if u.PharmacyID == pharmacy.ID {
				units = append(units, u)
			}
		}

		findCategory := func(code string) *productCategorySeed {
			for i := range cats {
				if cats[i].Code == code {
					return &cats[i]
				}
			}
			if len(cats) > 0 {
				return &cats[0]
			}
			return nil
		}

		findBaseUnit := func(label string) *productUnitSeed {
			// Prefer exact label + small unit
			for i := range units {
				if units[i].Label == label && units[i].Type == UnitTypeSmall {
					return &units[i]
				}
			}
			// Fallback: any small unit
			for i := range units {
				if units[i].Type == UnitTypeSmall {
					return &units[i]
				}
			}
			if len(units) > 0 {
				return &units[0]
			}
			return nil
		}

		// Pick 50 random templates for this pharmacy
		selected := pickRandomTemplates(productTemplates, 50)

		for i, t := range selected {
			cat := findCategory(t.CategoryCode)
			unit := findBaseUnit(t.BaseUnitLabel)
			if cat == nil || unit == nil {
				continue
			}

			price := t.BaseSellPrice
			sku := fmt.Sprintf("%s-%d", t.SKUPrefix, pharmacy.ID)
			barcode := fmt.Sprintf("8999999%05d%02d", pharmacy.ID, i+1) // Make barcode unique per product + pharmacy

			input := service.CreateProductInput{
				PharmacyID:    pharmacy.ID,
				Name:          t.Name,
				SKU:           sku,
				Barcode:       barcode,
				CategoryID:    &cat.ID,
				BaseUnitID:    &unit.ID,
				MinStock:      t.MinStock,
				BaseSellPrice: &price,
				IsActive:      true,
			}

			product, err := productSvc.Create(ctx, input)
			if err != nil {
				log.Fatal(err)
			}

			result = append(result, productSeed{
				ID:                 product.ID,
				CreateProductInput: input,
			})
		}
	}

	return result
}

// pickRandomTemplates returns n random items from the given slice.
func pickRandomTemplates(templates []productTemplate, n int) []productTemplate {
	if n > len(templates) {
		n = len(templates)
	}
	shuffled := make([]productTemplate, len(templates))
	copy(shuffled, templates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled[:n]
}

type productUnitConversionSeed struct {
	ID        int64
	ProductID int64
	UnitID    int64
}

// Will seed conversion from base_unit to a large type unit (i.e. TAB -> BOX: 500)
func seedProductUnitConversions(ctx context.Context, productSvc *service.Product, p []productSeed, pu []productUnitSeed) []productUnitConversionSeed {
	qtySeed := []int32{50, 100, 200, 500}

	var result []productUnitConversionSeed
	for _, product := range p {
		// pick random quantity
		randomQty := qtySeed[rand.Int()%len(qtySeed)]

		// get large unit type in this product's pharmacyID
		var productUnitLarge []productUnitSeed
		for _, unit := range pu {
			if unit.Type == UnitTypeLarge && unit.PharmacyID == product.PharmacyID {
				productUnitLarge = append(productUnitLarge, unit)
			}
		}

		// pick random large unit type
		randomUnit := productUnitLarge[rand.Int()%len(productUnitLarge)]

		conversion, err := productSvc.CreateUnitConversionForProductID(ctx, service.CreateUnitConversionInput{
			ProductID:          product.ID,
			UnitID:             randomUnit.ID,
			QuantityInBaseUnit: randomQty,
		})
		if err != nil {
			log.Fatal(err)
		}

		result = append(result, productUnitConversionSeed{
			ID:        conversion.ID,
			ProductID: conversion.ProductID,
			UnitID:    conversion.UnitID,
		})
	}

	return result
}
