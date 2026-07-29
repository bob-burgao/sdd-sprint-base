package server

import (
	"github.com/passadocar/go-service-base/app/item"
	"github.com/passadocar/go-service-base/cfg"
	"github.com/passadocar/go-service-base/internal/runtime"

	"github.com/gofiber/fiber/v2"
)

func (s *FiberServer) registerRoutes(rt *runtime.Runtime) {
	config := cfg.Env()

	s.App.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})

	s.App.Get("/up", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Registrar rotas dos módulos aqui (ver
	// docs/features/sprints/sprint-00-exemplo/features/new-item.md):
	item.RegisterRoutes(s.App, config)
}
