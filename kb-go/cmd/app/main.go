package main

import (
    "github.com/gin-gonic/gin"
    "github.com/yourname/kb-go/internal/config"
    "github.com/yourname/kb-go/internal/handler"
    "github.com/yourname/kb-go/internal/repository"
    "github.com/yourname/kb-go/internal/service"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    config.Load()

    db, err := gorm.Open(sqlite.Open(config.AppConfig.DB.DSN), &gorm.Config{})
    if err != nil {
        panic("数据库连接失败")
    }
    db.AutoMigrate(&model.Article{})

    repo := repository.NewArticleRepository(db)
    svc := service.NewArticleService(repo)
    h := handler.NewArticleHandler(svc)

    r := gin.Default()
    v1 := r.Group("/api/v1")
    {
        v1.POST("/articles", h.Create)
        // 其他路由...
    }

    r.Run(":8080")
}