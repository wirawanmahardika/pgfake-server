package api

import (
	"pgfake/internal/delivery/dto"
	"pgfake/internal/usecase"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v2"
)

type UserHandler interface {
	Register(c *fiber.Ctx) (err error)
	Login(c *fiber.Ctx) (err error)
	CreateApiKey(c *fiber.Ctx) (err error)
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

func (h *UserHanderImpl) Login(c *fiber.Ctx) (err error) {
	req := new(dto.UserLoginRequest)
	if err = c.BodyParser(req); err != nil {
		return pkg.BodyParserError
	}

	res, err := h.uc.Login(req)
	if err != nil {
		return
	}

	return c.JSON(res)
}

func (h *UserHanderImpl) CreateApiKey(c *fiber.Ctx) (err error) {
	idUser := pkg.GetUserID(c)
	if err = h.uc.CreateApiKey(idUser); err != nil {
		return
	}

	return c.SendString("Berhasil membuat api key")
}
