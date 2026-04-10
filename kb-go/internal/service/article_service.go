package service

import (
	"errors"
	"regexp"
	"strings"

	"gorm.io/gorm"
	"kb-go/internal/model"
	"kb-go/internal/repository"
)

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

var slugSanitizer = regexp.MustCompile(`[^a-z0-9\-]+`)

func generateSlug(title string) string {
	slug := strings.TrimSpace(strings.ToLower(title))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = slugSanitizer.ReplaceAllString(slug, "")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "article"
	}
	return slug
}

func (s *ArticleService) CreateArticle(a *model.Article) error {
	// 标题必须唯一
	if _, err := s.repo.FindByTitle(a.Title); err == nil {
		return model.ErrTitleExists
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// 内容长度限制
	if len(a.Content) > 50000 {
		return model.ErrContentTooLong
	}

	a.Slug = generateSlug(a.Title)
	return s.repo.Create(a)
}
