package http

import (
	"github.com/gofiber/fiber/v2"

	"badr/internal/adapters/in/http/handlers/users"
)

// SetupRoutes configures all HTTP routes for the application.
func SetupRoutes(app *fiber.App, listUsers users.UsersLister) {
	usersHandler := users.NewUsersHandler(listUsers)

	v1 := app.Group("/v1")
	v1.Get("/users", usersHandler.ListUsers)
}
