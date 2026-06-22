package graph

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"context"
)

func (r *postResolver) ID(ctx context.Context, obj *posts.Post) (int32, error) {
	return int32(obj.ID), nil
}

func (r *postResolver) AuthorID(ctx context.Context, obj *posts.Post) (int32, error) {
	return int32(obj.AuthorID), nil
}

func (r *postResolver) Comments(ctx context.Context, obj *posts.Post, limit int32, offset int32) ([]*comments.Comment, error) {
	loaders := LoadersFromContext(ctx)
	if loaders == nil {
		return r.commentServ.GetCommentsByPostID(ctx, obj.ID, int(limit), int(offset))
	}

	list, err := loaders.CommentsByPost.Load(ctx, obj.ID)()
	if err != nil {
		return nil, err
	}

	return paginate(list, int(limit), int(offset)), nil
}

func (r *Resolver) Post() PostResolver { return &postResolver{r} }

type postResolver struct{ *Resolver }

func paginate(list []*comments.Comment, limit, offset int) []*comments.Comment {
	if offset >= len(list) {
		return []*comments.Comment{}
	}

	end := offset + limit
	if end > len(list) {
		end = len(list)
	}

	return list[offset:end]
}
