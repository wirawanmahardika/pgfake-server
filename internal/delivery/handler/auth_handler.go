package handler

import (
	"pgfake/internal/delivery/dto"
	"pgfake/internal/usecase"
	"pgfake/pkg"
	"pgfake/views/pages"

	"github.com/gofiber/fiber/v3"
)

type AuthHandler interface {
	Register(c fiber.Ctx) error
	Login(c fiber.Ctx) error
	LoginPage(c fiber.Ctx) error
}

func NewAuthHandler(uc usecase.AuthUsecase) AuthHandler {
	return &authHandler{uc}
}

type authHandler struct {
	uc usecase.AuthUsecase
}

func (h *authHandler) LoginPage(c fiber.Ctx) error {
	ui := pages.Login(pages.LoginPageProps{})
	return pkg.Render(c, ui)
}

func (h *authHandler) Register(c fiber.Ctx) (err error) {
	req := new(dto.UserRegisterRequest)
	if err = c.Bind().JSON(req); err != nil {
		return pkg.BodyParserError
	}

	if err = h.uc.Register(req); err != nil {
		return
	}

	return c.SendString("Berhasil melakukan pendaftaran")
}

func (h *authHandler) Login(c fiber.Ctx) (err error) {
	req := new(dto.UserLoginRequest)
	if err = c.Bind().JSON(req); err != nil {
		return pkg.BodyParserError
	}

	res, err := h.uc.Login(req)
	if err != nil {
		return
	}

	return c.JSON(res)
}
