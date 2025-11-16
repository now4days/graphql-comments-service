package gql

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/now4days/comments-service/internal/db"
	"github.com/now4days/comments-service/internal/models"
)

const maxCommentLength = 2000

type mutationResolver struct{ *Resolver }

// Mutation этот метод нужен, чтобы *Resolver реализовал интерфейс ResolverRoot
func (r *Resolver) Mutation() MutationResolver {
	return &mutationResolver{r}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

// CreatePost создаёт новый пост.
func (r *mutationResolver) CreatePost(
	ctx context.Context,
	title string,
	content string,
	allowComments bool,
) (*models.Post, error) {
	post := models.Post{
		ID:            strconv.Itoa(rand.Int()),
		Title:         title,
		Content:       content,
		AllowComments: allowComments,
	}

	if err := db.DB.Create(&post).Error; err != nil {
		return nil, fmt.Errorf("create post: %w", err)
	}

	return &post, nil
}

// CreateComment создаёт новый комментарий к посту.
func (r *mutationResolver) CreateComment(
	ctx context.Context,
	postID string,
	content string,
	parentID *string,
) (*models.Comment, error) {
	if len(content) == 0 {
		return nil, fmt.Errorf("comment content must not be empty")
	}
	if len([]rune(content)) > maxCommentLength {
		return nil, fmt.Errorf("comment content exceeds %d characters", maxCommentLength)
	}

	var post models.Post
	if err := db.DB.First(&post, "id = ?", postID).Error; err != nil {
		return nil, fmt.Errorf("post %s not found: %w", postID, err)
	}
	if !post.AllowComments {
		return nil, fmt.Errorf("comments are not allowed for this post")
	}

	comment := models.Comment{
		ID:       strconv.Itoa(rand.Int()),
		Content:  content,
		PostID:   postID,
		ParentID: parentID,
	}

	if err := db.DB.Create(&comment).Error; err != nil {
		return nil, fmt.Errorf("create comment: %w", err)
	}

	// Уведомляем подписчиков.
	notifySubscribers(postID, &comment)

	return &comment, nil
}
