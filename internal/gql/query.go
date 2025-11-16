package gql

import (
	"context"

	"github.com/now4days/comments-service/internal/models"
	"github.com/now4days/comments-service/internal/services"
)

type queryResolver struct{ *Resolver }

// Query этот метод тоже нужен для интерфейса ResolverRoot
func (r *Resolver) Query() QueryResolver {
	return &queryResolver{r}
}

// Posts возвращает список постов с комментариями.
func (r *queryResolver) Posts(ctx context.Context) ([]*models.Post, error) {
	return services.ListPostsWithComments()
}

// Post возвращает один пост по ID с комментариями.
func (r *queryResolver) Post(ctx context.Context, id string) (*models.Post, error) {
	return services.GetPostWithComments(id)
}
