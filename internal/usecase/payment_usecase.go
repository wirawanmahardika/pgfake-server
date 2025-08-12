package usecase

import (
	"path/filepath"
	"pgfake/internal/delivery/dto"
	"pgfake/internal/domain"
	"pgfake/pkg"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentUsecase interface {
	Create(req *dto.CreatePaymentRequest) (err error)
}

func NewPaymentUsecase(db *gorm.DB, storage pkg.BlobStorage) PaymentUsecase {
	return &paymentUsecaseImpl{db, storage}
}

type paymentUsecaseImpl struct {
	db      *gorm.DB
	storage pkg.BlobStorage
}

func (uc *paymentUsecaseImpl) Create(req *dto.CreatePaymentRequest) (err error) {
	if err = pkg.Validation.Struct(req); err != nil {
		return
	}

	imageName := uuid.NewString() + filepath.Ext(req.Image.Filename)
	image, err := pkg.ValidateAndReadImage(req.Image, pkg.ImageValidatorConfig{MaxSizeMB: 2048, AllowExt: []string{".jpg", ".jpeg", ".png", ".webp"}})
	if err != nil {
		return
	}

	return uc.db.Transaction(func(tx *gorm.DB) (err error) {
		if err = tx.Create(&domain.Payment{Name: req.Name, Fee: req.Fee, Image: imageName}).Error; err != nil {
			return
		}

		return uc.storage.Upload(imageName, image)
	})
}
