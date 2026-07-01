package config

import (
	"fmt"
	"os"
	
	"github.com/joho/godotenv"
)

type Config struct {
	Addr              string
	DatabaseURL       string
	RedisURL          string
	MigrationsPath    string
	Env               string
	JWTIssuer         string
	AllowedOrigin     string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Addr:              	":" + getEnv("PORT"),
		DatabaseURL:       	getEnv("DATABASE_URL"),
		RedisURL:          	getEnv("REDIS_URL"),
		MigrationsPath:    	getEnv("MIGRATIONS_PATH"),
		Env:               	getEnv("ENV"),
		JWTIssuer:         	getEnv("JWT_ISSUER"),
		AllowedOrigin:    	getEnv("ALLOWED_ORIGIN"),
	}

	return cfg, nil
}

func getEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}