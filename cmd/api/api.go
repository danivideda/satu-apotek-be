package main

import (
	"log"
	"net/http"
	"time"

	"github.com/danivideda/satu-apotek-be/internal/config"
	"github.com/danivideda/satu-apotek-be/internal/http/handler"
	"github.com/danivideda/satu-apotek-be/internal/http/middleware"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type application struct {
	config     config.Config
	handler    handler.Handler
	middleware middleware.AppMiddleware
}

func (app *application) mount(corsConfig config.CORSConfig) http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   corsConfig.Origins,
		AllowedMethods:   []string{"GET", "POST", "DELETE", "PATCH"},
		AllowedHeaders:   []string{"X-CSRF-Token", "Content-Type"},
		AllowCredentials: true,
	}))

	// A good base middleware stack
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(chiMiddleware.Timeout(60 * time.Second))

	r.Route("/v1", func(r chi.Router) {
		// Only allow `application/json` for requests.
		r.Use(chiMiddleware.AllowContentType("application/json"))

		// ============================
		// Public Routes
		// ============================
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Health check: OK\n"))
		})

		// ============================
		// Auth Routes
		// ============================
		r.Route("/auth", func(r chi.Router) {
			r.Route("/owners", func(r chi.Router) {
				r.Post("/register", app.handler.Auth.OwnerRegister)
				r.Post("/login", app.handler.Auth.OwnerLogin)
				r.With(
					app.middleware.AuthOwner,
					app.middleware.CSRFProtectionOwner,
				).Post("/logout", app.handler.Auth.OwnerLogout)
				r.With(app.middleware.AuthOwner).Get("/check", app.handler.Auth.OwnerCheck)
			})

			r.Route("/users", func(r chi.Router) {
				r.Use(app.middleware.AuthPharmacy)
				r.Post("/login", app.handler.Auth.UserLogin)
				r.With(
					app.middleware.AuthUser,
					app.middleware.CSRFProtectionUser,
				).Post("/logout", app.handler.Auth.UserLogout)
				r.With(app.middleware.AuthUser).Get("/check", app.handler.Auth.UserCheck)
			})

			r.Route("/pharmacies", func(r chi.Router) {
				r.Post("/connect", app.handler.Auth.PharmacyConnect)
				r.With(app.middleware.AuthPharmacy).Get("/check", app.handler.Auth.PharmacyCheck)
			})
		})

		// ============================
		// Authenticated Owner Routes
		// ============================
		r.Route("/owner", func(r chi.Router) {
			r.Use(app.middleware.AuthOwner)
			r.Use(app.middleware.CSRFProtectionOwner)

			r.Get("/profile", app.handler.Owner.GetByID)

			r.Route("/pharmacies", func(r chi.Router) {
				r.Get("/", app.handler.Pharmacy.GetByOwner)
				r.Post("/create", app.handler.Pharmacy.Create)

				r.Route("/{appID}", func(r chi.Router) {
					r.Use(app.middleware.GuardPharmacyDetailByOwner)

					r.Get("/", app.handler.Pharmacy.GetDetailByAppID)
					r.Route("/code", func(r chi.Router) {
						r.Get("/", app.handler.Pharmacy.GetCodeByPharmacy)
						r.Post("/create", app.handler.Pharmacy.CreateCode)
					})
				})
			})

			r.Route("/users", func(r chi.Router) {
				r.Post("/create", app.handler.User.Create)
			})
		})

		// ============================
		// Authenticated Pharmacy Routes
		// ============================
		r.Route("/pharmacy", func(r chi.Router) {
			r.Use(app.middleware.AuthPharmacy)
			r.Get("/landing", app.handler.Pharmacy.GetLanding)
		})

		// ============================
		// Authenticated User Routes
		// ============================
		r.Route("/user", func(r chi.Router) {
			r.Use(app.middleware.AuthPharmacy)
			r.Use(app.middleware.AuthUser)
			r.Use(app.middleware.CSRFProtectionUser)

			r.Route("/products", func(r chi.Router) {
				r.Get("/", app.handler.Product.GetAllByPharmacyID)
				r.Post("/create", app.handler.Product.Create)

				r.Route("/{productID}", func(r chi.Router) {
					// TODO: delete productCtx middleware, because it's only needed for GET.
					// --- The method CREATE, DELETE, and PATCH doesn't need the context
					r.Use(app.middleware.ProductCtx)
					// TODO: Add guard to check the product belongs to current authd pharmacyID
					// REVISED: Don't add the guard, just use repository with pharmacyID everytime
					r.Get("/", app.handler.Product.GetByID)
				})
			})

			r.Route("/product-units", func(r chi.Router) {
				r.Get("/", app.handler.Product.GetAllUnitByPharmacyID)
				r.Post("/", app.handler.ProductUnit.Create)
				r.Route("/{unitID}", func(r chi.Router) {
					r.Get("/", app.handler.ProductUnit.Get)
					r.Patch("/", app.handler.ProductUnit.Update)
					r.Delete("/", app.handler.ProductUnit.Delete)
				})
			})

			r.Route("/product-unit-conversions", func(r chi.Router) {
				r.Post("/", app.handler.Product.CreateUnitConversion)
				r.Route("/{unitConversionID}", func(r chi.Router) {
					r.Get("/", nil) // Get unit conversion
					r.Patch("/", nil) // Update unit conversion
					r.Delete("/", nil) // Delete unit conversion
				})

			})

			r.Route("/users", func(r chi.Router) {
				r.Get("/profile", app.handler.User.GetProfile)
				r.Post("/profile/edit/save", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("edit profile save")) })
			})
		})
	})

	return r
}

func (app *application) run(mux http.Handler) error {
	srv := http.Server{
		Addr:         app.config.Addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 30,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Listening on http://%s", app.config.Addr)

	return srv.ListenAndServe()
}
