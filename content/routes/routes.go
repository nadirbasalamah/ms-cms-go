package routes

import (
	"common/dtos"
	"common/middlewares"
	"content-service/features"
	"content-service/handlers"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
)

func NewApp(service features.Service) *fiber.App {
	app := fiber.New()
	app.Use(helmet.New())
	contentHandler := handlers.NewContent(service)

	contents := app.Group("/contents")
	contents.Post("/", middlewares.ValidateBody(&dtos.CreateContentRequest{}), contentHandler.Create)
	contents.Get("/", contentHandler.List)
	contents.Get("/:id", contentHandler.Get)
	contents.Put("/:id", middlewares.ValidateBody(&dtos.UpdateContentRequest{}), contentHandler.Update)
	contents.Delete("/:id", contentHandler.Delete)

	return app
}
