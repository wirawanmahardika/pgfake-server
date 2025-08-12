package dto

import "mime/multipart"

type CreatePaymentRequest struct {
	Name  string  `form:"name" validate:"required,max=100"`
	Fee   float64 `form:"fee" validate:"required"`
	Image *multipart.FileHeader
}
