package main

import (
	"pgfake/config"
	"pgfake/internal/infrastructure"
)

func main() {
	db := infrastructure.GetDBConnection()
	server := infrastructure.FiberServer(db)

	server.Listen("127.0.0.1:" + config.AppConfig.Port)
}
