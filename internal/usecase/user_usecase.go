package usecase

import (
	"pgfake/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserUsecase interface {
	CreateApiKey(idUser string) (err error)
}

func NewUserUsecase(db *gorm.DB) UserUsecase {
	return &userUsecaseImpl{db}
}

type userUsecaseImpl struct {
	db *gorm.DB
}

func (uc *userUsecaseImpl) CreateApiKey(idUser string) (err error) {
	return uc.db.Model(&domain.User{ID: idUser}).UpdateColumn("api_key", uuid.NewString()).Error
}
