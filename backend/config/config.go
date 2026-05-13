package config

import "os"

type Config struct {
	Port      string
	JWTSecret string
	DBPath    string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev_secret_change_me"
	}
	db := os.Getenv("DB_PATH")
	if db == "" {
		db = "itstep.db"
	}
	return Config{Port: port, JWTSecret: secret, DBPath: db}
}
