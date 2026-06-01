package handler

import (
	"pgfake/internal/usecase"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v3"
)

type UserHandler interface {
	CreateApiKey(c fiber.Ctx) (err error)
}

func NewUserHandler(uc usecase.UserUsecase) UserHandler {
	return &UserHanderImpl{uc}
}

type UserHanderImpl struct {
	uc usecase.UserUsecase
}

func (h *UserHanderImpl) CreateApiKey(c fiber.Ctx) (err error) {
	idUser := pkg.GetUserID(c)
	if err = h.uc.CreateApiKey(idUser); err != nil {
		return
	}

	return c.SendString("Berhasil membuat api key")
}
