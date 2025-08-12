package main

import (
	"pgfake/config"
	"pgfake/internal/infrastructure"
	"pgfake/pkg"
)

func main() {
	storage := pkg.NewBlobStorage()
	db := infrastructure.GetDBConnection()
	server := infrastructure.FiberServer(db, storage)

	server.Listen("127.0.0.1:" + config.AppConfig.Port)
}
