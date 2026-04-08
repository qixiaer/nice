package service

import (
	"kb-go/internal/model"
	"kb-go/internal/repository"
	"strings"
)

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

// generateSlug 生成 URL 友好的 slug
func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// 可以后续扩展处理其他特殊字符
	return slug
}

func (s *ArticleService) CreateArticle(a *model.Article) error {
	// 业务逻辑1：标题必须唯一
	if _, err := s.repo.FindByTitle(a.Title); err == nil {
		return model.ErrTitleExists
	}

	// 业务逻辑2：内容长度限制
	if len(a.Content) > 50000 {
		return model.ErrContentTooLong
	}

	// 业务逻辑3：自动生成 slug
	a.Slug = generateSlug(a.Title)

	return s.repo.Create(a)
}
