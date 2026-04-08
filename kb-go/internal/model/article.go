package model

import "time"

type Article struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Title     string    `gorm:"uniqueIndex;size:200;not null" json:"title" binding:"required,min=3,max=200"`
	Slug      string    `gorm:"uniqueIndex;size:200" json:"slug"`
	Content   string    `gorm:"type:text;not null" json:"content" binding:"required,min=10"`
	Category  string    `gorm:"size:100" json:"category" binding:"required,oneof=技术 产品 管理 其他"`
	Author    string    `gorm:"size:100" json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrTitleExists    = NewBusinessError("标题已存在")
	ErrContentTooLong = NewBusinessError("内容超过50000字符")
)

type BusinessError struct {
	Msg string
}

func (e BusinessError) Error() string {
	return e.Msg
}

func NewBusinessError(msg string) error {
	return BusinessError{Msg: msg}
}
