package service_test

import (
	"Ozon/internal/core/posts"
	"Ozon/internal/service"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreatePost_Success(t *testing.T) {
	repo := newFakePostRepo()
	svc := service.NewPostService(discardLogger(), repo)

	p, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID:        1,
		Title:           "Hello",
		Content:         "World",
		CommentsEnabled: true,
	})

	require.NoError(t, err)
	require.Equal(t, "Hello", p.Title)
}

func TestCreatePost_NilPost(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), nil)

	require.ErrorIs(t, err, posts.ErrPostIsEmpty)
}

func TestCreatePost_ZeroAuthorID(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID: 0,
		Title:    "Hello",
		Content:  "World",
	})

	require.ErrorIs(t, err, posts.ErrIncorrectAuthorId)
}

func TestCreatePost_EmptyTitle(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID: 1,
		Title:    "",
		Content:  "World",
	})

	require.ErrorIs(t, err, posts.ErrPostTitleEmpty)
}

func TestCreatePost_TitleTooLong(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID: 1,
		Title:    strings.Repeat("a", 256),
		Content:  "World",
	})

	require.ErrorIs(t, err, posts.ErrPostTitleTooLong)
}

func TestCreatePost_TitleExactlyAtLimit(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID: 1,
		Title:    strings.Repeat("a", 255),
		Content:  "World",
	})

	require.NoError(t, err, "255 символов — граница, должна проходить")
}

func TestCreatePost_EmptyContent(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.CreatePost(context.Background(), &posts.Post{
		AuthorID: 1,
		Title:    "Hello",
		Content:  "",
	})

	require.ErrorIs(t, err, posts.ErrPostContentEmpty)
}

func TestGetPostByID_Success(t *testing.T) {
	repo := newFakePostRepo()
	repo.posts[5] = &posts.Post{ID: 5, Title: "test"}
	svc := service.NewPostService(discardLogger(), repo)

	p, err := svc.GetPostByID(context.Background(), 5)

	require.NoError(t, err)
	require.Equal(t, 5, p.ID)
}

func TestGetPostByID_InvalidID(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.GetPostByID(context.Background(), 0)

	require.ErrorIs(t, err, posts.ErrIncorrectPostId)
}

func TestGetPostByID_NotFound(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.GetPostByID(context.Background(), 999)

	require.ErrorIs(t, err, posts.ErrPostNotFound)
}

func TestGetPostsList_InvalidLimit(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.GetPostsList(context.Background(), 0, 0)

	require.ErrorIs(t, err, posts.ErrIncorrectLimit)
}

func TestGetPostsList_NegativeOffset(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	_, err := svc.GetPostsList(context.Background(), 10, -1)

	require.ErrorIs(t, err, posts.ErrIncorrectOffset)
}

func TestGetPostsList_Success(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	result, err := svc.GetPostsList(context.Background(), 10, 0)

	require.NoError(t, err)
	require.Nil(t, result)
}

func TestSetCommentsEnabled_Success(t *testing.T) {
	repo := newFakePostRepo()
	repo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}
	svc := service.NewPostService(discardLogger(), repo)

	err := svc.SetCommentsEnabled(context.Background(), 1, false)

	require.NoError(t, err)
	require.False(t, repo.posts[1].CommentsEnabled)
}

func TestSetCommentsEnabled_InvalidPostID(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	err := svc.SetCommentsEnabled(context.Background(), 0, false)

	require.ErrorIs(t, err, posts.ErrIncorrectPostId)
}

func TestSetCommentsEnabled_PostNotFound(t *testing.T) {
	svc := service.NewPostService(discardLogger(), newFakePostRepo())

	err := svc.SetCommentsEnabled(context.Background(), 999, false)

	require.ErrorIs(t, err, posts.ErrPostNotFound)
}
