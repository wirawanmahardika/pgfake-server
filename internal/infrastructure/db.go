package infrastructure

import (
	"pgfake/config"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetDBConnection() (db *gorm.DB) {
	dsn := config.AppConfig.DbUrl
	// dialect := fmt.Sprintf(
	// 	"%s:%s@tcp(127.0.0.1:%s)/%s?parseTime=true",
	// 	config.AppConfig.DbUsername,
	// 	config.AppConfig.DbPassword,
	// 	config.AppConfig.DbPort,
	// 	config.AppConfig.DbName,
	// )

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(err)
	}
	return
}
