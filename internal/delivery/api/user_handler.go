package api

import (
	"pgfake/internal/delivery/dto"
	"pgfake/internal/usecase"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v2"
)

type UserHandler interface {
	Register(c *fiber.Ctx) (err error)
}

func NewUserHandler(uc usecase.UserUsecase) UserHandler {
	return &UserHanderImpl{uc}
}

type UserHanderImpl struct {
	uc usecase.UserUsecase
}

func (h *UserHanderImpl) Register(c *fiber.Ctx) (err error) {
	req := new(dto.UserRegisterRequest)
	if err = c.BodyParser(req); err != nil {
		return pkg.BodyParserError
	}

	if err = h.uc.Register(req); err != nil {
		return
	}

	return c.SendString("Berhasil melakukan pendaftaran")
}
