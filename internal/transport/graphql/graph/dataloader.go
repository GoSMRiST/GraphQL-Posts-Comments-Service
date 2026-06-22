package graph

import (
	"Ozon/internal/core/comments"
	"context"
	"net/http"
	"sort"

	"github.com/graph-gophers/dataloader/v7"
)

type Loaders struct {
	CommentsByPost  *dataloader.Loader[int, []*comments.Comment]
	RepliesByParent *dataloader.Loader[int, []*comments.Comment]
}

type loadersCtxKey struct{}

func LoaderMiddleware(commentServ comments.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			loaders := NewLoaders(commentServ)
			ctx := context.WithValue(r.Context(), loadersCtxKey{}, loaders)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func LoadersFromContext(ctx context.Context) *Loaders {
	loaders, _ := ctx.Value(loadersCtxKey{}).(*Loaders)
	return loaders
}

func NewLoaders(svc comments.Service) *Loaders {
	return &Loaders{
		CommentsByPost: dataloader.NewBatchedLoader(
			func(ctx context.Context, postIDs []int) []*dataloader.Result[[]*comments.Comment] {
				return batchByKey(postIDs, func(c *comments.Comment) int { return c.PostID }, func() ([]*comments.Comment, error) {
					return svc.GetCommentsByPostIDs(ctx, postIDs)
				})
			},
		),
		RepliesByParent: dataloader.NewBatchedLoader(
			func(ctx context.Context, parentIDs []int) []*dataloader.Result[[]*comments.Comment] {
				return batchByKey(parentIDs, func(c *comments.Comment) int { return *c.ParentID }, func() ([]*comments.Comment, error) {
					return svc.GetCommentsByParentIDs(ctx, parentIDs)
				})
			},
		),
	}
}

func batchByKey(ids []int, keyOf func(*comments.Comment) int, fetch func() ([]*comments.Comment, error)) []*dataloader.Result[[]*comments.Comment] {
	res := make([]*dataloader.Result[[]*comments.Comment], len(ids))

	all, err := fetch()
	if err != nil {
		for i := range res {
			res[i] = &dataloader.Result[[]*comments.Comment]{Error: err}
		}
		return res
	}

	grouped := make(map[int][]*comments.Comment, len(ids))
	for _, c := range all {
		grouped[keyOf(c)] = append(grouped[keyOf(c)], c)
	}

	for key, list := range grouped {
		sort.Slice(list, func(i, j int) bool {
			return list[i].CreatedAt.Before(list[j].CreatedAt)
		})
		grouped[key] = list
	}

	for i, id := range ids {
		res[i] = &dataloader.Result[[]*comments.Comment]{Data: grouped[id]}
	}

	return res
}
