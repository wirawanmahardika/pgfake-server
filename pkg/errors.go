package pkg

import "github.com/gofiber/fiber/v3"

var BodyParserError = fiber.NewError(400, "request body tidak valid")
