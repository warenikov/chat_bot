// Package api wires up the HTTP router, middleware and handlers.
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/warenikov/chat_bot/internal/api/handlers"
	"github.com/warenikov/chat_bot/internal/api/handlers/admin"
	"github.com/warenikov/chat_bot/internal/api/handlers/superadmin"
	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
	"github.com/warenikov/chat_bot/internal/scraper"
	"github.com/warenikov/chat_bot/internal/service"
)

// NewRouter builds the chi router with all routes wired up.
func NewRouter(
	authSvc service.AuthService,
	productSvc service.ProductService,
	userSvc service.UserService,
	orderRepo repository.OrderRepository,
	tenantRepo repository.TenantRepository,
	scraperImporter *scraper.Importer,
) http.Handler {
	r := chi.NewRouter()

	// Global middleware.
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	// Handlers.
	authH := handlers.NewAuthHandler(authSvc)
	productH := admin.NewProductHandler(productSvc)
	userH := admin.NewUserHandler(userSvc)
	orderH := admin.NewOrderHandler(orderRepo)
	tenantH := admin.NewTenantAdminHandler(tenantRepo)
	scraperH := admin.NewScraperHandler(scraperImporter)
	saH := superadmin.NewTenantHandler(tenantRepo)

	authenticate := apimw.Authenticate(authSvc)

	// Swagger UI.
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Public auth routes.
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authH.Register)
		r.Post("/login", authH.Login)
		r.Post("/refresh", authH.Refresh)
		r.With(authenticate).Get("/me", authH.Me)
	})

	// Admin routes (owner + manager).
	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Use(authenticate)
		r.Use(apimw.RequireRole(domain.RoleOwner, domain.RoleManager))

		// Tenant — owner only.
		r.With(apimw.RequireRole(domain.RoleOwner)).Get("/tenant", tenantH.Get)
		r.With(apimw.RequireRole(domain.RoleOwner)).Put("/tenant/settings", tenantH.UpdateSettings)
		r.With(apimw.RequireRole(domain.RoleOwner)).Put("/tenant/llm-config", tenantH.UpdateLLMConfig)

		// Products.
		r.Route("/products", func(r chi.Router) {
			r.Get("/", productH.List)
			r.Post("/", productH.Create)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", productH.Get)
				r.Put("/", productH.Update)
				r.Delete("/", productH.Delete)
			})
		})

		// Users.
		r.Route("/users", func(r chi.Router) {
			r.Get("/", userH.List)
			r.With(apimw.RequireRole(domain.RoleOwner)).Delete("/{id}/taste-profile", userH.DeleteTasteProfile)
		})

		// Orders.
		r.Route("/orders", func(r chi.Router) {
			r.Get("/", orderH.List)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", orderH.Get)
				r.Patch("/status", orderH.UpdateStatus)
			})
		})

		// Scraper — owner only.
		r.With(apimw.RequireRole(domain.RoleOwner)).Post("/scraper/run", scraperH.Run)
	})

	// Superadmin routes.
	r.Route("/api/v1/superadmin", func(r chi.Router) {
		r.Use(authenticate)
		r.Use(apimw.RequireRole(domain.RoleSuperAdmin))

		r.Route("/tenants", func(r chi.Router) {
			r.Get("/", saH.ListAll)
			r.Get("/{id}", saH.Get)
			r.Patch("/{id}/activate", saH.Activate)
			r.Patch("/{id}/deactivate", saH.Deactivate)
		})
	})

	return r
}
