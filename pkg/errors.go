package pkg

import "github.com/gofiber/fiber/v2"

var BodyParserError = fiber.NewError(400, "request body tidak valid")
