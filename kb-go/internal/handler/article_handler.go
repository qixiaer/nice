package handler
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/yourname/kb-go/internal/model"
    "github.com/yourname/kb-go/internal/service"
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
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, a)
}

// 其他路由类似