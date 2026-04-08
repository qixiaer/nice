package main

import (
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
	// 加载配置
	config.Load()

	// 连接数据库
	db, err := gorm.Open(sqlite.Open(config.AppConfig.DB.DSN), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 自动迁移表结构
	if err := db.AutoMigrate(&model.Article{}); err != nil {
		panic("数据库迁移失败: " + err.Error())
	}

	// 依赖注入
	repo := repository.NewArticleRepository(db)
	svc := service.NewArticleService(repo)
	h := handler.NewArticleHandler(svc)

	// 启动 Gin 服务
	r := gin.Default()
	v1 := r.Group("/api/v1")
	{
		v1.POST("/articles", h.Create)
		// 后续可以继续添加其他路由
	}

	r.Run(":8080")
}
