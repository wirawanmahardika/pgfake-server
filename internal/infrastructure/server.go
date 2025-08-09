package infrastructure

import (
	"pgfake/config"

	"github.com/gofiber/fiber/v2"
)

func FiberServer() (app *fiber.App) {
	return fiber.New(fiber.Config{
		AppName: config.AppConfig.AppName,
	})
}
