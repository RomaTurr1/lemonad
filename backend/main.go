package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"itstep-system/config"
	"itstep-system/handlers"
	"itstep-system/models"
	"itstep-system/repositories"
	"itstep-system/routes"
	"itstep-system/services"
	"itstep-system/utils"
	"log"
)

func seed(dbPath string, repo *repositories.Repository) {
	var count int64
	repo.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}
	adminHash, _ := utils.HashPassword("admin123")
	studentHash, _ := utils.HashPassword("student123")
	repo.DB.Create(&models.User{Email: "admin@itstep.kz", PasswordHash: adminHash, Role: models.RoleAdmin, FirstName: "Admin", LastName: "ITSTEP", Direction: "Administration", Bio: "Администратор системы"})
	repo.DB.Create(&models.User{Email: "student@itstep.kz", PasswordHash: studentHash, Role: models.RoleStudent, FirstName: "Ramazan", LastName: "Student", GroupName: "WEB-1", Course: "2", Direction: "Fullstack", Interests: "Go, React, UI"})
	repo.DB.Create(&models.Club{Name: "Web Club", Description: "Клуб веб-разработки: React, Go, базы данных", Schedule: "Пятница 16:00", Contact: "webclub@itstep.kz"})
	repo.DB.Create(&models.Club{Name: "GameDev Club", Description: "Создание игр на Unity и Godot", Schedule: "Среда 17:00", Contact: "gamedev@itstep.kz"})
	repo.DB.Create(&models.News{Title: "Добро пожаловать в ITSTEP Connect", Content: "Теперь студенты могут общаться, искать клубы и читать новости колледжа.", Type: "announcement"})
}

func main() {
	cfg := config.Load()
	db, err := config.ConnectDatabase(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	repo := repositories.New(db)
	seed(cfg.DBPath, repo)
	svc := services.New(repo, cfg.JWTSecret)
	h := handlers.New(svc)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))
	routes.Setup(r, h, cfg.JWTSecret)
	log.Println("Backend запущен на http://localhost:" + cfg.Port)
	r.Run(":" + cfg.Port)
}
