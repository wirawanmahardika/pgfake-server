package infrastructure

import (
	"fmt"
	"pgfake/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetDBConnection() (db *gorm.DB) {
	dialect := fmt.Sprintf(
		"%s:%s@tcp(127.0.0.1:%s)/%s?parseTime=true",
		config.AppConfig.DbUsername,
		config.AppConfig.DbPassword,
		config.AppConfig.DbPort,
		config.AppConfig.DbName,
	)

	db, err := gorm.Open(mysql.Open(dialect), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(err)
	}
	return
}
