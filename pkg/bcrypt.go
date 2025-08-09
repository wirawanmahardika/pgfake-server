package pkg

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (result string, err error) {
	passInByte, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	result = string(passInByte)
	return
}
