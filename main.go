package main

import (
	"pgfake/config"
	"pgfake/internal/infrastructure"
)

func main() {
	infrastructure.GetDBConnection()
	server := infrastructure.FiberServer()

	server.Listen("127.0.0.1:" + config.AppConfig.Port)
}
