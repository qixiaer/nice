package main

import (
	"fmt"
	"log"

	"kb-go/internal/config"
	"kb-go/internal/handler"
	"kb-go/internal/model"
	"kb-go/internal/repository"
	"kb-go/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	config.Load()

	db, err := gorm.Open(sqlite.Open(config.AppConfig.DB.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&model.Article{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	repo := repository.NewArticleRepository(db)
	svc := service.NewArticleService(repo)
	h := handler.NewArticleHandler(svc)

	r := gin.Default()
	v1 := r.Group("/api/v1")
	{
		v1.POST("/articles", h.Create)
	}

	port := config.AppConfig.Server.Port
	if port == 0 {
		port = 8080
	}

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
