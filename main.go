package main

import (
	"explano-video-export/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Explano Video Export Service",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Routes
	app.Post("/render/zoom", handlers.HandleZoomRender)
	app.Post("/render/zoom/batch", handlers.HandleBatchZoomRender)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"service": "explano-video-export",
		})
	})

	// Start server
	log.Println("Starting Explano Video Export Service on :3000")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}
