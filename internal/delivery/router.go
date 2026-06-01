package api

import (
	"pgfake/internal/delivery/handler"
	"pgfake/internal/delivery/middleware"
	"pgfake/internal/usecase"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Router(router *fiber.App, db *gorm.DB, storage pkg.BlobStorage) {
	authRoute(router, db)
	userRoute(router, db)
	paymentRoute(router, db, storage)
}

func authRoute(router *fiber.App, db *gorm.DB) {
	authUsecase := usecase.NewAuthUsecase(db)
	authHandler := handler.NewAuthHandler(authUsecase)

	router.Get("/login", authHandler.LoginPage)

	router.Post("/register", authHandler.Register)
	router.Post("/login", authHandler.Login)

}

func userRoute(router *fiber.App, db *gorm.DB) {
	userUsecase := usecase.NewUserUsecase(db)
	userHandler := handler.NewUserHandler(userUsecase)

	userRouter := router.Group("/users")

	userRouter.Use(middleware.JwtAuth)
	userRouter.Post("/api-key", userHandler.CreateApiKey)
}

func paymentRoute(router *fiber.App, db *gorm.DB, storage pkg.BlobStorage) {
	paymentUsecase := usecase.NewPaymentUsecase(db, storage)
	paymentHandler := handler.NewPaymentHandler(paymentUsecase)

	paymentRoute := router.Group("/payments")
	paymentRoute.Use(middleware.JwtAuth)
	paymentRoute.Post("/", paymentHandler.Create)
}
