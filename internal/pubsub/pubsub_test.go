package pubsub_test

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/pubsub"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPubSub_SubscribeAndReceive(t *testing.T) {
	broker := pubsub.NewCommentBroker()

	ch, unsub := broker.Subscribe(1)
	defer unsub()

	comment := &comments.Comment{ID: 1, PostID: 1, Text: "hello"}
	broker.Publish(comment)

	select {
	case got := <-ch:
		require.Equal(t, comment.ID, got.ID)
	case <-time.After(time.Second):
		t.Fatal("тайм-аут: подписчик не получил комментарий")
	}
}

func TestPubSub_OnlyCorrectPostID(t *testing.T) {
	broker := pubsub.NewCommentBroker()

	ch1, unsub1 := broker.Subscribe(1)
	defer unsub1()
	ch2, unsub2 := broker.Subscribe(2)
	defer unsub2()

	broker.Publish(&comments.Comment{ID: 10, PostID: 1, Text: "for post 1"})

	select {
	case got := <-ch1:
		require.Equal(t, 1, got.PostID)
	case <-time.After(time.Second):
		t.Fatal("подписчик поста 1 не получил комментарий")
	}

	select {
	case <-ch2:
		t.Fatal("подписчик поста 2 не должен получать комментарий для поста 1")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestPubSub_MultipleSubscribers(t *testing.T) {
	broker := pubsub.NewCommentBroker()

	ch1, unsub1 := broker.Subscribe(1)
	defer unsub1()
	ch2, unsub2 := broker.Subscribe(1)
	defer unsub2()

	broker.Publish(&comments.Comment{ID: 1, PostID: 1, Text: "broadcast"})

	for _, ch := range []chan *comments.Comment{ch1, ch2} {
		select {
		case got := <-ch:
			require.Equal(t, 1, got.PostID)
		case <-time.After(time.Second):
			t.Fatal("один из подписчиков не получил комментарий")
		}
	}
}

func TestPubSub_Unsubscribe(t *testing.T) {
	broker := pubsub.NewCommentBroker()

	ch, unsub := broker.Subscribe(1)
	unsub()

	require.NotPanics(t, func() {
		broker.Publish(&comments.Comment{ID: 1, PostID: 1, Text: "after unsub"})
	})

	// Канал закрыт, читаем zero-value
	_, open := <-ch
	require.False(t, open, "канал должен быть закрыт после отписки")
}

func TestPubSub_PublishNoSubscribers(t *testing.T) {
	broker := pubsub.NewCommentBroker()

	require.NotPanics(t, func() {
		broker.Publish(&comments.Comment{ID: 1, PostID: 1, Text: "no one here"})
	})
}
