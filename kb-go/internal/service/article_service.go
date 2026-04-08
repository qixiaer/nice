package service

import (
    "github.com/yourname/kb-go/internal/model"
    "github.com/yourname/kb-go/internal/repository"
)

type ArticleService struct {
    repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
    return &ArticleService{repo: repo}
}

func (s *ArticleService) CreateArticle(a *model.Article) error {
    // 业务逻辑1：标题唯一性检查
    if _, err := s.repo.FindByTitle(a.Title); err == nil {
        return model.ErrTitleExists
    }

    // 业务逻辑2：内容长度校验
    if err := a.Validate(); err != nil {
        return err
    }

    // 业务逻辑3：自动生成slug
    a.Slug = generateSlug(a.Title)

    return s.repo.Create(a)
}

// 其他业务方法...