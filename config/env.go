package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName   string
	Port      string
	GoEnv     string
	JwtSecret string

	DbUrl      string
	DbUsername string
	DbPassword string
	DbName     string
	DbPort     string

	AWSBucket   string
	AWSEndpoint string
}

var AppConfig *Config

func init() {
	if os.Getenv("GO_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			panic("failed to load env variables")
		}
	}

	AppConfig = &Config{
		AppName:     os.Getenv("APP_NAME"),
		Port:        os.Getenv("PORT"),
		GoEnv:       os.Getenv("GO_ENV"),
		JwtSecret:   os.Getenv("JWT_SECRET"),
		DbUsername:  os.Getenv("DB_USERNAME"),
		DbUrl:       os.Getenv("DB_URL"),
		DbPassword:  os.Getenv("DB_PASSWORD"),
		DbName:      os.Getenv("DB_NAME"),
		DbPort:      os.Getenv("DB_PORT"),
		AWSBucket:   os.Getenv("AWS_BUCKET"),
		AWSEndpoint: os.Getenv("AWS_ENDPOINT"),
	}
}
