package usecase

import (
	"pgfake/internal/delivery/dto"
	"pgfake/internal/domain"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type UserUsecase interface {
	Register(req *dto.UserRegisterRequest) (err error)
}

func NewUserUsecase(db *gorm.DB) UserUsecase {
	return &userUsecaseImpl{db}
}

type userUsecaseImpl struct {
	db *gorm.DB
}

func (uc *userUsecaseImpl) Register(req *dto.UserRegisterRequest) (err error) {
	if err = pkg.Validation.Struct(req); err != nil {
		return
	}

	var countUser int64
	if err = uc.db.Model(&domain.User{}).Where("email = ?", req.Email).Count(&countUser).Error; err != nil {
		return
	} else if countUser > 0 {
		return fiber.NewError(403, "email sudah terdaftar")
	}

	hashedPass, err := pkg.HashPassword(req.Password)
	if err != nil {
		return
	}

	user := domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPass,
	}
	return uc.db.Create(&user).Error
}
