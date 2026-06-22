package graph

import (
	"Ozon/internal/core/comments"
	"context"
)

func (r *commentResolver) ID(ctx context.Context, obj *comments.Comment) (int32, error) {
	return int32(obj.ID), nil
}

func (r *commentResolver) PostID(ctx context.Context, obj *comments.Comment) (int32, error) {
	return int32(obj.PostID), nil
}

func (r *commentResolver) ParentID(ctx context.Context, obj *comments.Comment) (*int32, error) {
	if obj.ParentID == nil {
		return nil, nil
	}

	v := int32(*obj.ParentID)

	return &v, nil
}

func (r *commentResolver) Replies(ctx context.Context, obj *comments.Comment, limit int32, offset int32) ([]*comments.Comment, error) {
	loaders := LoadersFromContext(ctx)
	if loaders == nil {
		return r.commentServ.GetCommentsByParentID(ctx, obj.ID, int(limit), int(offset))
	}

	list, err := loaders.RepliesByParent.Load(ctx, obj.ID)()
	if err != nil {
		return nil, err
	}

	return paginate(list, int(limit), int(offset)), nil
}

func (r *Resolver) Comment() CommentResolver { return &commentResolver{r} }

type commentResolver struct{ *Resolver }
