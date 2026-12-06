package database

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/rhakagesa/go-hmvc/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// EnsureDatabase membuat database bila belum ada (konek tanpa nama db dulu).
func EnsureDatabase(cfg *config.Config) {
	conn, err := sql.Open("mysql", cfg.DSNNoDB())
	if err != nil {
		log.Fatalf("gagal koneksi MySQL: %v", err)
	}
	defer conn.Close()

	_, err = conn.Exec("CREATE DATABASE IF NOT EXISTS `" + cfg.DBName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	if err != nil {
		log.Fatalf("gagal membuat database: %v", err)
	}
}

// Connect membuka koneksi GORM ke MySQL.
func Connect(cfg *config.Config) *gorm.DB {
	level := logger.Warn
	if !cfg.IsProduction() {
		level = logger.Warn
	}

	gdb, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger:  logger.Default.LogMode(level),
		NowFunc: func() time.Time { return time.Now().Local() },
	})
	if err != nil {
		log.Fatalf("gagal membuka database: %v", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		log.Fatalf("gagal mengambil pool: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return gdb
}
