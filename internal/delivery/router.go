package api

import (
	"pgfake/internal/delivery/api"
	"pgfake/internal/delivery/middleware"
	"pgfake/internal/usecase"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Router(router *fiber.App, db *gorm.DB, storage pkg.BlobStorage) {
	userRoute(router, db)
	paymentRoute(router, db, storage)
}

func userRoute(router *fiber.App, db *gorm.DB) {
	userUsecase := usecase.NewUserUsecase(db)
	userHandler := api.NewUserHandler(userUsecase)

	userRouter := router.Group("/users")
	userRouter.Post("/register", userHandler.Register)
	userRouter.Post("/login", userHandler.Login)

	userRouter.Use(middleware.JwtAuth)
	userRouter.Post("/api-key", userHandler.CreateApiKey)
}

func paymentRoute(router *fiber.App, db *gorm.DB, storage pkg.BlobStorage) {
	paymentUsecase := usecase.NewPaymentUsecase(db, storage)
	paymentHandler := api.NewPaymentHandler(paymentUsecase)

	paymentRoute := router.Group("/payments")
	paymentRoute.Use(middleware.JwtAuth)
	paymentRoute.Post("/", paymentHandler.Create)
}
