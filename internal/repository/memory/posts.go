package memory

import (
	"Ozon/internal/core/posts"
	"context"
	"sort"
	"sync"
	"time"
)

type PostRepository struct {
	mu     sync.RWMutex
	byID   map[int]*posts.Post
	nextID int
}

func NewPostRepository() *PostRepository {
	return &PostRepository{
		byID:   make(map[int]*posts.Post),
		nextID: 1,
	}
}

func (r *PostRepository) CreatePost(_ context.Context, post *posts.Post) (*posts.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.store(post), nil
}

func (r *PostRepository) GetPostByID(_ context.Context, id int) (*posts.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	post, ok := r.byID[id]
	if !ok {
		return nil, posts.ErrPostNotFound
	}

	cp := *post

	return &cp, nil
}

func (r *PostRepository) GetPostList(_ context.Context, limit, offset int) ([]*posts.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	all := make([]*posts.Post, 0, len(r.byID))

	for _, p := range r.byID {
		cp := *p
		all = append(all, &cp)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})

	return paginate(all, limit, offset), nil
}

func (r *PostRepository) SetCommentsEnabled(_ context.Context, postID int, enabled bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	post, ok := r.byID[postID]
	if !ok {
		return posts.ErrPostNotFound
	}

	post.CommentsEnabled = enabled
	post.UpdatedAt = time.Now()

	return nil
}

func (r *PostRepository) Seed(post *posts.Post) *posts.Post {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.store(post)
}

func (r *PostRepository) store(post *posts.Post) *posts.Post {
	now := time.Now()

	stored := *post
	stored.ID = r.nextID
	r.nextID++

	if stored.CreatedAt.IsZero() {
		stored.CreatedAt = now
	}
	if stored.UpdatedAt.IsZero() {
		stored.UpdatedAt = now
	}

	r.byID[stored.ID] = &stored

	out := stored

	return &out
}
