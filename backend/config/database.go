package config

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"itstep-system/models"
)

func ConnectDatabase(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	err = db.AutoMigrate(
		&models.User{}, &models.Post{}, &models.Comment{}, &models.Reaction{},
		&models.FriendRequest{}, &models.Friendship{}, &models.Message{},
		&models.Club{}, &models.ClubMember{}, &models.News{},
	)
	return db, err
}
