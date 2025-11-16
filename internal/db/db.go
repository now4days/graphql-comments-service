package db

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"

	"github.com/now4days/comments-service/internal/models"
)

var DB *gorm.DB

// InitDB открывает соединение с Postgres и запускает автомиграции.
func InitDB(dsn string) error {
	var err error

	DB, err = gorm.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open postgres connection: %w", err)
	}

	if err := DB.AutoMigrate(&models.Post{}, &models.Comment{}).Error; err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	return nil
}

// Close закрывает соединение с базой.
func Close() {
	if DB != nil {
		_ = DB.Close()
	}
}
