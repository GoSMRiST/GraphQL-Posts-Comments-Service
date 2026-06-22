package memory

import (
	"Ozon/internal/core/comments"
	"context"
	"sort"
	"sync"
	"time"
)

type CommentRepository struct {
	mu     sync.RWMutex
	byID   map[int]*comments.Comment
	nextID int
}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{
		byID:   make(map[int]*comments.Comment),
		nextID: 1,
	}
}

func (r *CommentRepository) CreateComment(_ context.Context, c *comments.Comment) (*comments.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()

	stored := *c
	stored.ID = r.nextID
	r.nextID++
	stored.CreatedAt = now
	stored.UpdatedAt = now

	r.byID[stored.ID] = &stored

	out := stored

	return &out, nil
}

func (r *CommentRepository) GetCommentByID(_ context.Context, id int) (*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.byID[id]
	if !ok {
		return nil, comments.ErrCommentNotFound
	}

	cp := *c

	return &cp, nil
}

func (r *CommentRepository) GetCommentsByPostID(_ context.Context, postID, limit, offset int) ([]*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := r.matchSorted(func(c *comments.Comment) bool { return c.PostID == postID })

	return paginate(list, limit, offset), nil
}

func (r *CommentRepository) GetCommentsByPostIDs(_ context.Context, postIDs []int) ([]*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	set := toSet(postIDs)

	return r.matchSorted(func(c *comments.Comment) bool { return set[c.PostID] }), nil
}

func (r *CommentRepository) GetCommentsByParentID(_ context.Context, parentID, limit, offset int) ([]*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := r.matchSorted(func(c *comments.Comment) bool {
		return c.ParentID != nil && *c.ParentID == parentID
	})

	return paginate(list, limit, offset), nil
}

func (r *CommentRepository) GetCommentsByParentIDs(_ context.Context, parentIDs []int) ([]*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	set := toSet(parentIDs)

	list := r.matchSorted(func(c *comments.Comment) bool {
		return c.ParentID != nil && set[*c.ParentID]
	})

	return list, nil
}

func (r *CommentRepository) GetCommentsByIDs(_ context.Context, ids []int) ([]*comments.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	set := toSet(ids)

	return r.matchSorted(func(c *comments.Comment) bool { return set[c.ID] }), nil
}

func (r *CommentRepository) matchSorted(match func(*comments.Comment) bool) []*comments.Comment {
	list := make([]*comments.Comment, 0)

	for _, c := range r.byID {
		if match(c) {
			cp := *c
			list = append(list, &cp)
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})

	return list
}
