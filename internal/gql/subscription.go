package gql

import (
	"context"
	"sync"

	"github.com/now4days/comments-service/internal/models"
)

type subscriptionResolver struct{ *Resolver }

// Subscription asdf
func (r *Resolver) Subscription() SubscriptionResolver {
	return &subscriptionResolver{r}
}

var (
	subscribersMu sync.Mutex
	subscribers   = make(map[string][]chan *models.Comment)
)

// CommentAdded подписывает клиента на новые комментарии к посту.
func (r *subscriptionResolver) CommentAdded(
	ctx context.Context,
	postID string,
) (<-chan *models.Comment, error) {
	ch := make(chan *models.Comment, 1)

	subscribersMu.Lock()
	subscribers[postID] = append(subscribers[postID], ch)
	subscribersMu.Unlock()

	go func() {
		<-ctx.Done()

		subscribersMu.Lock()
		defer subscribersMu.Unlock()

		chs := subscribers[postID]
		newList := make([]chan *models.Comment, 0, len(chs))
		for _, c := range chs {
			if c != ch {
				newList = append(newList, c)
			}
		}
		if len(newList) == 0 {
			delete(subscribers, postID)
		} else {
			subscribers[postID] = newList
		}
		close(ch)
	}()

	return ch, nil
}

// notifySubscribers рассылает новый комментарий всем подписчикам поста.
func notifySubscribers(postID string, comment *models.Comment) {
	subscribersMu.Lock()
	defer subscribersMu.Unlock()

	chs := subscribers[postID]
	for _, ch := range chs {
		select {
		case ch <- comment:
		default:
			// канал забит — пропускаем, чтобы не блокировать
		}
	}
}
