package boot

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"

	apphttp "badr/internal/adapters/in/http"
)

// APIBoot builds the HTTP app with every module's routes mounted.
func APIBoot(db *gorm.DB) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(recover.New())

	apphttp.SetupRoutes(app, ListUsersBoot(db))

	return app
}
