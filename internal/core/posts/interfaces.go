package posts

import "context"

type Repository interface {
	CreatePost(ctx context.Context, post *Post) (*Post, error)

	GetPostByID(ctx context.Context, id int) (*Post, error)
	GetPostList(ctx context.Context, limit, offset int) ([]*Post, error)

	SetCommentsEnabled(ctx context.Context, postID int, blocked bool) error
}

type Service interface {
	CreatePost(ctx context.Context, post *Post) (*Post, error)

	GetPostByID(ctx context.Context, id int) (*Post, error)
	GetPostsList(ctx context.Context, limit int, offset int) ([]*Post, error)

	SetCommentsEnabled(ctx context.Context, postID int, blocked bool) error
}
