package pubsub

import (
	"Ozon/internal/core/comments"
	"sync"
)

// CommentBroker рассылает новые комментарии подписчикам конкретного постаID.
// Реализация — in-process (без внешней шины), что соответствует одному
// инстансу сервиса; при горизонтальном масштабировании сюда можно подставить
// Redis Pub/Sub или NATS, сохранив тот же интерфейс Publish/Subscribe.
type CommentBroker struct {
	mu          sync.Mutex
	subscribers map[int]map[chan *comments.Comment]struct{}
}

func NewCommentBroker() *CommentBroker {
	return &CommentBroker{
		subscribers: make(map[int]map[chan *comments.Comment]struct{}),
	}
}

// Subscribe регистрирует канал для постаID и возвращает функцию отписки.
// Канал буферизован, чтобы публикация не блокировалась на медленном клиенте.
func (b *CommentBroker) Subscribe(postID int) (ch chan *comments.Comment, unsubscribe func()) {
	ch = make(chan *comments.Comment, 16)

	b.mu.Lock()
	if b.subscribers[postID] == nil {
		b.subscribers[postID] = make(map[chan *comments.Comment]struct{})
	}
	b.subscribers[postID][ch] = struct{}{}
	b.mu.Unlock()

	unsubscribe = func() {
		b.mu.Lock()
		defer b.mu.Unlock()

		if subs, ok := b.subscribers[postID]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(b.subscribers, postID)
			}
		}

		close(ch)
	}

	return ch, unsubscribe
}

// Publish уведомляет всех подписчиков постаID о новом комментарии.
// Не блокирует вызывающего: если у подписчика забит буфер, событие для него
// пропускается, остальные подписчики получают уведомление без задержки.
func (b *CommentBroker) Publish(comment *comments.Comment) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for ch := range b.subscribers[comment.PostID] {
		select {
		case ch <- comment:
		default:
		}
	}
}
