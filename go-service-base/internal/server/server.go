package server

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/passadocar/go-service-base/cfg"
	"github.com/passadocar/go-service-base/internal/runtime"
)

type FiberServer struct {
	*fiber.App
}

func New(rt *runtime.Runtime) *FiberServer {
	config := cfg.Env()

	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: config.ServiceName,
			AppName:      config.ServiceName,
		}),
	}

	server.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false,
		MaxAge:           300,
	}))

	server.Use(logger.New(logger.Config{
		TimeFormat: time.RFC3339Nano,
		Format:     "[${ip}]:${port} ${status} - ${method} ${path}\n",
	}))

	server.registerRoutes(rt)

	return server
}
