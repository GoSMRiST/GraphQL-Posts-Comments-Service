package graph

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"Ozon/internal/transport/graphql/graph/model"
	"context"
)

func (r *mutationResolver) SetCommentsEnabled(ctx context.Context, postID int32, enabled bool) (bool, error) {
	err := r.postServ.SetCommentsEnabled(ctx, int(postID), enabled)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *mutationResolver) CreateComment(ctx context.Context, postID int32, parentID *int32, text string) (*comments.Comment, error) {
	var parent *int

	if parentID != nil {
		p := int(*parentID)
		parent = &p
	}

	comment := &comments.Comment{
		PostID:   int(postID),
		ParentID: parent,
		Text:     text,
	}

	return r.commentServ.CreateComment(ctx, comment)
}

func (r *mutationResolver) CreatePost(ctx context.Context, input model.NewPostInput) (*posts.Post, error) {
	post := &posts.Post{
		AuthorID:        int(input.AuthorID),
		Title:           input.Title,
		Content:         input.Content,
		CommentsEnabled: input.CommentsEnable,
	}

	return r.postServ.CreatePost(ctx, post)
}

func (r *queryResolver) GetPost(ctx context.Context, id int32) (*posts.Post, error) {
	return r.postServ.GetPostByID(ctx, int(id))
}

func (r *queryResolver) GetPostsList(ctx context.Context, limit int32, offset int32) ([]*posts.Post, error) {
	return r.postServ.GetPostsList(ctx, int(limit), int(offset))
}

func (r *queryResolver) GetComment(ctx context.Context, id int32) (*comments.Comment, error) {
	return r.commentServ.GetCommentByID(ctx, int(id))
}

func (r *queryResolver) GetComments(ctx context.Context, ids []int32) ([]*comments.Comment, error) {
	intIDs := make([]int, len(ids))

	for i, id := range ids {
		intIDs[i] = int(id)
	}

	return r.commentServ.GetCommentsByIDs(ctx, intIDs)
}

func (r *subscriptionResolver) CommentAdded(ctx context.Context, postID int32) (<-chan *comments.Comment, error) {
	ch, unsubscribe := r.broker.Subscribe(int(postID))

	go func() {
		<-ctx.Done()
		unsubscribe()
	}()

	return ch, nil
}

func (r *Resolver) Mutation() MutationResolver         { return &mutationResolver{r} }
func (r *Resolver) Query() QueryResolver               { return &queryResolver{r} }
func (r *Resolver) Subscription() SubscriptionResolver { return &subscriptionResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }
