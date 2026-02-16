package database

import (
	"gorm.io/gorm"
	"trails.aveead.com/auth/internal/models"
)

func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.OAuthClient{},
		&models.AuthorizationCode{},
		&models.AccessToken{},
		&models.RefreshToken{},
	)
}
