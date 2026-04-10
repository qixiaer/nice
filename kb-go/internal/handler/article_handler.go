package handler

import (
	"errors"
	"net/http"

	"kb-go/internal/model"
	"kb-go/internal/service"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	service *service.ArticleService
}

func NewArticleHandler(s *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{service: s}
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var a model.Article

	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreateArticle(&a); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, model.ErrTitleExists) || errors.Is(err, model.ErrContentTooLong) {
			status = http.StatusUnprocessableEntity
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "文章创建成功",
		"data":    a,
	})
}
