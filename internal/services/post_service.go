package services

import (
	"fmt"

	"github.com/now4days/comments-service/internal/db"
	"github.com/now4days/comments-service/internal/models"
)

// ListPostsWithComments возвращает все посты с комментариями.
func ListPostsWithComments() ([]*models.Post, error) {
	var posts []*models.Post
	if err := db.DB.Preload("Comments").Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("select posts: %w", err)
	}
	return posts, nil
}

// GetPostWithComments возвращает один пост по ID вместе с комментариями.
func GetPostWithComments(id string) (*models.Post, error) {
	var post models.Post
	if err := db.DB.Preload("Comments").First(&post, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("select post %s: %w", id, err)
	}
	return &post, nil
}
