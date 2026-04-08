package repository

import (
	"github.com/yourname/kb-go/internal/model"
	"gorm.io/gorm"
)

// ArticleRepository 文章数据访问层（Repository）
type ArticleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 构造函数
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create 创建文章
func (r *ArticleRepository) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

// FindByID 根据ID查找文章
func (r *ArticleRepository) FindByID(id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// FindByTitle 根据标题查找文章（用于业务层标题唯一性校验）
func (r *ArticleRepository) FindByTitle(title string) (*model.Article, error) {
	var article model.Article
	err := r.db.Where("title = ?", title).First(&article).Error
	return &article, err
}

// FindAll 获取所有文章（生产环境建议加分页，这里先保持简单）
func (r *ArticleRepository) FindAll() ([]model.Article, error) {
	var articles []model.Article
	err := r.db.Find(&articles).Error
	return articles, err
}

// Update 更新文章（全量更新，GORM会自动更新 UpdatedAt）
func (r *ArticleRepository) Update(article *model.Article) error {
	return r.db.Save(article).Error
}

// Delete 根据ID删除文章（软删除，如果模型有 DeletedAt 字段）
func (r *ArticleRepository) Delete(id uint) error {
	return r.db.Delete(&model.Article{}, id).Error
}

// FindByCategory 根据分类查找文章（扩展业务常用方法）
func (r *ArticleRepository) FindByCategory(category string) ([]model.Article, error) {
	var articles []model.Article
	err := r.db.Where("category = ?", category).Find(&articles).Error
	return articles, err
}