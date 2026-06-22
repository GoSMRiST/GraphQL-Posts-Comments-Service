package comments

import "context"

type Repository interface {
	CreateComment(ctx context.Context, c *Comment) (*Comment, error)

	GetCommentByID(ctx context.Context, id int) (*Comment, error)
	GetCommentsByPostID(ctx context.Context, postID int, limit int, offset int) ([]*Comment, error)
	GetCommentsByPostIDs(ctx context.Context, postIDs []int) ([]*Comment, error)
	GetCommentsByParentID(ctx context.Context, parentID int, limit int, offset int) ([]*Comment, error)
	GetCommentsByParentIDs(ctx context.Context, parentIDs []int) ([]*Comment, error)
	GetCommentsByIDs(ctx context.Context, ids []int) ([]*Comment, error)
}

type Service interface {
	CreateComment(ctx context.Context, comment *Comment) (*Comment, error)

	GetCommentByID(ctx context.Context, id int) (*Comment, error)
	GetCommentsByPostID(ctx context.Context, postID int, limit int, offset int) ([]*Comment, error)
	GetCommentsByPostIDs(ctx context.Context, postIDs []int) ([]*Comment, error)
	GetCommentsByIDs(ctx context.Context, ids []int) ([]*Comment, error)
	GetCommentsByParentID(ctx context.Context, parentID int, limit int, offset int) ([]*Comment, error)
	GetCommentsByParentIDs(ctx context.Context, parentIDs []int) ([]*Comment, error)
}
