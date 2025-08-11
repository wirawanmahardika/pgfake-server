package api

import (
	"pgfake/internal/delivery/api"
	"pgfake/internal/delivery/middleware"
	"pgfake/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Router(router *fiber.App, db *gorm.DB) {
	userRoute(router, db)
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
