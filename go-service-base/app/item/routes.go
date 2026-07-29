package item

import (
	"github.com/passadocar/go-service-base/cfg"
	"github.com/passadocar/go-service-base/internal/database/postgres"
	"github.com/passadocar/go-service-base/internal/server/middleware"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes registra as rotas do módulo Item — módulo de exemplo do
// projeto base, ver docs/features/sprints/sprint-00-exemplo/features/new-item.md.
func RegisterRoutes(app *fiber.App, config *cfg.Environment) {
	db := postgres.GetDatabase(config.PostgresDSN)

	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	group := app.Group("/api/v1/items")

	group.Get("/health", handler.HealthCheck)

	group.Post("/",
		middleware.JWTAuthMiddleware(config),
		middleware.RequireAnyPermission(cfg.PERMISSION_ITEM_CREATE, cfg.PERMISSION_ITEM_ADMIN),
		handler.CreateItem,
	)

	// /paginated precisa ser registrada antes de /:id, senão seria
	// capturada como path param.
	group.Get("/paginated",
		middleware.JWTAuthMiddleware(config),
		middleware.RequireAnyPermission(cfg.PERMISSION_ITEM_LIST, cfg.PERMISSION_ITEM_ADMIN),
		handler.FindItemsPaginated,
	)

	group.Get("/:id",
		middleware.JWTAuthMiddleware(config),
		middleware.RequireAnyPermission(cfg.PERMISSION_ITEM_LIST, cfg.PERMISSION_ITEM_ADMIN),
		handler.GetItemByID,
	)
}
