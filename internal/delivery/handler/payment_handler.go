package handler

import (
	"pgfake/internal/delivery/dto"
	"pgfake/internal/usecase"

	"github.com/gofiber/fiber/v3"
)

type PaymentHandler interface {
	Create(c fiber.Ctx) (err error)
}

func NewPaymentHandler(uc usecase.PaymentUsecase) PaymentHandler {
	return &paymentHandlerImpl{uc}
}

type paymentHandlerImpl struct {
	uc usecase.PaymentUsecase
}

func (h *paymentHandlerImpl) Create(c fiber.Ctx) (err error) {
	req := new(dto.CreatePaymentRequest)
	if err = c.Bind().Form(req); err != nil {
		return
	}

	req.Image, err = c.FormFile("image")
	if err != nil {
		return fiber.NewError(404, "gambar dari payment harus ada")
	}

	if err = h.uc.Create(req); err != nil {
		return
	}

	return c.SendString("Berhasil membuat payment baru")
}
