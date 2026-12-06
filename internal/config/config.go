package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi aplikasi dari environment/.env.
type Config struct {
	AppName string
	AppEnv  string
	Port    string
	AppURL  string

	DBHost string
	DBPort string
	DBName string
	DBUser string
	DBPass string

	SessionSecret string
}

// Load membaca .env (bila ada) lalu environment.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppName:       getenv("APP_NAME", "Go HMVC"),
		AppEnv:        getenv("APP_ENV", "local"),
		Port:          getenv("APP_PORT", "8080"),
		AppURL:        getenv("APP_URL", "http://localhost:8080"),
		DBHost:        getenv("DB_HOST", "127.0.0.1"),
		DBPort:        getenv("DB_PORT", "3306"),
		DBName:        getenv("DB_NAME", "go_hmvc"),
		DBUser:        getenv("DB_USER", "root"),
		DBPass:        getenv("DB_PASS", ""),
		SessionSecret: getenv("SESSION_SECRET", "ubah-secret-ini"),
	}
}

// DSN membentuk MySQL DSN untuk GORM.
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}

// DSNNoDB membentuk DSN tanpa nama database (untuk membuat database bila belum ada).
func (c *Config) DSNNoDB() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort)
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
