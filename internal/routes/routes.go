package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/age-calculator/internal/handler"
)

// RegisterRoutes registers all API routes
func RegisterRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	registerUserRoutes(app.Group("/users"), userHandler)

	api := app.Group("/api")
	v1 := api.Group("/v1")
	registerUserRoutes(v1.Group("/users"), userHandler)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
}

func registerUserRoutes(users fiber.Router, userHandler *handler.UserHandler) {
	users.Post("", userHandler.CreateUser)
	users.Get("", userHandler.GetAllUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
