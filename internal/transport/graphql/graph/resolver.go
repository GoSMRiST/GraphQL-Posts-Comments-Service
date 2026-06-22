package graph

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"Ozon/internal/pubsub"
)

type Resolver struct {
	postServ    posts.Service
	commentServ comments.Service
	broker      *pubsub.CommentBroker
}

func NewResolver(postServ posts.Service, commentServ comments.Service, broker *pubsub.CommentBroker) *Resolver {
	return &Resolver{
		postServ:    postServ,
		commentServ: commentServ,
		broker:      broker,
	}
}
