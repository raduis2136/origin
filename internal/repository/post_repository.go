package repository

import (
	"errors"

	"radius/internal/model"

	"gorm.io/gorm"
)

type PostRepository interface {
	Create(post *model.Post) error
	FindByIDAndUserID(id uint, userID uint) (*model.Post, error)
	ListByUserID(userID uint, offset int, limit int) ([]model.Post, int64, error)
	Update(post *model.Post) error
	DeleteByIDAndUserID(id uint, userID uint) (bool, error)
}

type gormPostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &gormPostRepository{db: db}
}

func (r *gormPostRepository) Create(post *model.Post) error {
	return r.db.Create(post).Error
}

func (r *gormPostRepository) FindByIDAndUserID(id uint, userID uint) (*model.Post, error) {
	var post model.Post
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &post, nil
}

func (r *gormPostRepository) ListByUserID(userID uint, offset int, limit int) ([]model.Post, int64, error) {
	var total int64
	if err := r.db.Model(&model.Post{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	posts := make([]model.Post, 0)
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

func (r *gormPostRepository) Update(post *model.Post) error {
	return r.db.Model(&model.Post{}).Where("id = ? AND user_id = ?", post.ID, post.UserID).Updates(map[string]interface{}{
		"title":   post.Title,
		"content": post.Content,
	}).Error
}

func (r *gormPostRepository) DeleteByIDAndUserID(id uint, userID uint) (bool, error) {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Post{})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
