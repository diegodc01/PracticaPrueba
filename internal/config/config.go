package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	SvcName string
	SvcPort string
	SvcEnv  string
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("No se encontró archivo .env, usando variables del sistema")
	}

	return &Config{
		SvcName: getEnv("SVC_NAME", "PRUEBA"),
		SvcPort: getEnv("SVC_PORT", "8080"),
		SvcEnv:  getEnv("SVC_ENV", "production"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
