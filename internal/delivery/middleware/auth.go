package middleware

import (
	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3/extractors"
)

var JwtAuth = jwtware.New(jwtware.Config{
	SigningKey: jwtware.SigningKey{Key: []byte("secret")},
	Extractor:  extractors.FromAuthHeader("Bearer"),
})
