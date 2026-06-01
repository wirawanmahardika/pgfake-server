package usecase

import (
	"errors"
	"pgfake/internal/delivery/dto"
	"pgfake/internal/domain"
	"pgfake/pkg"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserUsecase interface {
	Register(req *dto.UserRegisterRequest) (err error)
	Login(req *dto.UserLoginRequest) (res dto.UserLoginResponse, err error)
	CreateApiKey(idUser string) (err error)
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
		pkg.Logger.Error(err)
		return
	} else if countUser > 0 {
		return fiber.NewError(403, "email sudah terdaftar")
	}

	hashedPass, err := pkg.HashPassword(req.Password)
	if err != nil {
		pkg.Logger.Error(err)
		return
	}

	user := domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPass,
	}
	return uc.db.Create(&user).Error
}

func (uc *userUsecaseImpl) Login(req *dto.UserLoginRequest) (res dto.UserLoginResponse, err error) {
	if err = pkg.Validation.Struct(req); err != nil {
		return
	}

	var user domain.User
	if err = uc.db.Take(&user, "email = ?", req.Email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = fiber.NewError(401, "email tidak terdaftar")
			return
		}

		pkg.Logger.Error(err)
		return
	}

	if err = pkg.VerifyPassword(user.Password, req.Password); err != nil {
		err = fiber.NewError(401, "Password salah")
		return
	}

	token, err := pkg.CreateJWTToken(user.ID)
	if err != nil {
		pkg.Logger.Error(err)
		return
	}

	res.Message = "berhasil login"
	res.Token = token
	return
}

func (uc *userUsecaseImpl) CreateApiKey(idUser string) (err error) {
	return uc.db.Model(&domain.User{ID: idUser}).UpdateColumn("api_key", uuid.NewString()).Error
}
