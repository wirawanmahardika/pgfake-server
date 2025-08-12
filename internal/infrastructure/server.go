package infrastructure

import (
	"pgfake/config"
	api "pgfake/internal/delivery"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func FiberServer(db *gorm.DB, storage pkg.BlobStorage) (app *fiber.App) {
	app = fiber.New(fiber.Config{
		AppName: config.AppConfig.AppName,
	})

	api.Router(app, db, storage)
	return
}
