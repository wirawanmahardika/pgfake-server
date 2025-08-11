package middleware

import (
	"pgfake/config"

	jwtware "github.com/gofiber/contrib/jwt"
)

var JwtAuth = jwtware.New(jwtware.Config{
	SigningKey: jwtware.SigningKey{Key: []byte(config.AppConfig.JwtSecret)},
})
