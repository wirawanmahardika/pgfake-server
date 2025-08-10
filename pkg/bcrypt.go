package pkg

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (result string, err error) {
	passInByte, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	result = string(passInByte)
	return
}

func VerifyPassword(pass, plainPass string) (err error) {
	return bcrypt.CompareHashAndPassword([]byte(pass), []byte(plainPass))
}
