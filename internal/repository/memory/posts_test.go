package memory_test

import (
	"Ozon/internal/core/posts"
	"Ozon/internal/repository/memory"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemoryPost_CreateAndGetByID(t *testing.T) {
	repo := memory.NewPostRepository()
	ctx := context.Background()

	p, err := repo.CreatePost(ctx, &posts.Post{
		AuthorID:        1,
		Title:           "Test",
		Content:         "Content",
		CommentsEnabled: true,
	})

	require.NoError(t, err)
	require.Equal(t, 1, p.ID)
	require.Equal(t, "Test", p.Title)
	require.False(t, p.CreatedAt.IsZero())

	got, err := repo.GetPostByID(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, p.ID, got.ID)
}

func TestMemoryPost_GetByID_NotFound(t *testing.T) {
	repo := memory.NewPostRepository()

	_, err := repo.GetPostByID(context.Background(), 999)

	require.ErrorIs(t, err, posts.ErrPostNotFound)
}

func TestMemoryPost_GetList_Pagination(t *testing.T) {
	repo := memory.NewPostRepository()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		repo.CreatePost(ctx, &posts.Post{AuthorID: 1, Title: "t", Content: "c"})
	}

	page1, err := repo.GetPostList(ctx, 3, 0)
	require.NoError(t, err)
	require.Len(t, page1, 3)

	page2, err := repo.GetPostList(ctx, 3, 3)
	require.NoError(t, err)
	require.Len(t, page2, 2)
}

func TestMemoryPost_GetList_OffsetBeyondSize(t *testing.T) {
	repo := memory.NewPostRepository()
	ctx := context.Background()

	repo.CreatePost(ctx, &posts.Post{AuthorID: 1, Title: "t", Content: "c"})

	result, err := repo.GetPostList(ctx, 10, 100)

	require.NoError(t, err)
	require.Empty(t, result)
}

func TestMemoryPost_SetCommentsEnabled(t *testing.T) {
	repo := memory.NewPostRepository()
	ctx := context.Background()

	p, _ := repo.CreatePost(ctx, &posts.Post{AuthorID: 1, Title: "t", Content: "c", CommentsEnabled: true})

	err := repo.SetCommentsEnabled(ctx, p.ID, false)
	require.NoError(t, err)

	got, _ := repo.GetPostByID(ctx, p.ID)
	require.False(t, got.CommentsEnabled)

	err = repo.SetCommentsEnabled(ctx, p.ID, true)
	require.NoError(t, err)

	got, _ = repo.GetPostByID(ctx, p.ID)
	require.True(t, got.CommentsEnabled)
}

func TestMemoryPost_SetCommentsEnabled_NotFound(t *testing.T) {
	repo := memory.NewPostRepository()

	err := repo.SetCommentsEnabled(context.Background(), 999, false)

	require.ErrorIs(t, err, posts.ErrPostNotFound)
}

func TestMemoryPost_ConcurrentCreate(t *testing.T) {
	repo := memory.NewPostRepository()
	ctx := context.Background()

	done := make(chan struct{})

	for i := 0; i < 50; i++ {
		go func() {
			repo.CreatePost(ctx, &posts.Post{AuthorID: 1, Title: "t", Content: "c"})
			done <- struct{}{}
		}()
	}

	for i := 0; i < 50; i++ {
		<-done
	}

	result, err := repo.GetPostList(ctx, 100, 0)
	require.NoError(t, err)
	require.Len(t, result, 50)
}
