package service_test

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"Ozon/internal/service"
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakePostRepo struct {
	mu    sync.Mutex
	posts map[int]*posts.Post
}

func newFakePostRepo() *fakePostRepo {
	return &fakePostRepo{posts: make(map[int]*posts.Post)}
}

func (f *fakePostRepo) CreatePost(_ context.Context, p *posts.Post) (*posts.Post, error) {
	return p, nil
}

func (f *fakePostRepo) GetPostByID(_ context.Context, id int) (*posts.Post, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, ok := f.posts[id]
	if !ok {
		return nil, posts.ErrPostNotFound
	}
	return p, nil
}

func (f *fakePostRepo) GetPostList(_ context.Context, _, _ int) ([]*posts.Post, error) {
	return nil, nil
}

func (f *fakePostRepo) SetCommentsEnabled(_ context.Context, postID int, enabled bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, ok := f.posts[postID]
	if !ok {
		return posts.ErrPostNotFound
	}
	p.CommentsEnabled = enabled
	return nil
}

type fakeCommentRepo struct {
	mu        sync.Mutex
	comments  map[int]*comments.Comment
	nextID    int
	createErr error
}

func newFakeCommentRepo() *fakeCommentRepo {
	return &fakeCommentRepo{comments: make(map[int]*comments.Comment), nextID: 1}
}

func (f *fakeCommentRepo) CreateComment(_ context.Context, c *comments.Comment) (*comments.Comment, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	stored := *c
	stored.ID = f.nextID
	f.nextID++
	f.comments[stored.ID] = &stored

	return &stored, nil
}

func (f *fakeCommentRepo) GetCommentByID(_ context.Context, id int) (*comments.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	c, ok := f.comments[id]
	if !ok {
		return nil, comments.ErrCommentNotFound
	}
	return c, nil
}

func (f *fakeCommentRepo) GetCommentsByPostID(_ context.Context, _, _, _ int) ([]*comments.Comment, error) {
	return nil, nil
}
func (f *fakeCommentRepo) GetCommentsByPostIDs(_ context.Context, _ []int) ([]*comments.Comment, error) {
	return nil, nil
}
func (f *fakeCommentRepo) GetCommentsByParentID(_ context.Context, _, _, _ int) ([]*comments.Comment, error) {
	return nil, nil
}
func (f *fakeCommentRepo) GetCommentsByParentIDs(_ context.Context, _ []int) ([]*comments.Comment, error) {
	return nil, nil
}
func (f *fakeCommentRepo) GetCommentsByIDs(_ context.Context, _ []int) ([]*comments.Comment, error) {
	return nil, nil
}

type fakePublisher struct {
	mu        sync.Mutex
	published []*comments.Comment
}

func (f *fakePublisher) Publish(c *comments.Comment) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.published = append(f.published, c)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestCreateComment_Success(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	commentRepo := newFakeCommentRepo()
	pub := &fakePublisher{}

	svc := service.NewCommentService(discardLogger(), commentRepo, postRepo, pub)

	created, err := svc.CreateComment(context.Background(), &comments.Comment{
		PostID: 1,
		Text:   "hello world",
	})

	require.NoError(t, err)
	require.Equal(t, "hello world", created.Text)
	require.Len(t, pub.published, 1, "новый комментарий должен публиковаться подписчикам")
}

func TestCreateComment_NilComment(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.CreateComment(context.Background(), nil)

	require.ErrorIs(t, err, comments.ErrCommentIsEmpty)
}

func TestCreateComment_PostNotFound(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 999, Text: "x"})

	require.ErrorIs(t, err, posts.ErrPostNotFound)
}

func TestCreateComment_CommentsDisabled(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: false}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, &fakePublisher{})

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: "x"})

	require.ErrorIs(t, err, comments.ErrCommentsDisabled)
}

func TestCreateComment_EmptyText(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, &fakePublisher{})

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: ""})

	require.ErrorIs(t, err, comments.ErrCommentIsEmpty)
}

func TestCreateComment_TextTooLong(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, &fakePublisher{})

	longText := strings.Repeat("a", 2001)

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: longText})

	require.ErrorIs(t, err, comments.ErrCommentLimitText)
}

func TestCreateComment_TextExactlyAtLimit(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, &fakePublisher{})

	exactText := strings.Repeat("a", 2000)

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: exactText})

	require.NoError(t, err, "2000 символов — это граница, она должна проходить")
}

func TestCreateComment_ReplyToValidParent(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	commentRepo := newFakeCommentRepo()
	parent, err := commentRepo.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: "parent"})
	require.NoError(t, err)

	svc := service.NewCommentService(discardLogger(), commentRepo, postRepo, &fakePublisher{})

	reply, err := svc.CreateComment(context.Background(), &comments.Comment{
		PostID:   1,
		ParentID: &parent.ID,
		Text:     "reply",
	})

	require.NoError(t, err)
	require.Equal(t, parent.ID, *reply.ParentID)
}

func TestCreateComment_ReplyToParentFromAnotherPost(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}
	postRepo.posts[2] = &posts.Post{ID: 2, CommentsEnabled: true}

	commentRepo := newFakeCommentRepo()
	parent, err := commentRepo.CreateComment(context.Background(), &comments.Comment{PostID: 2, Text: "parent on post 2"})
	require.NoError(t, err)

	svc := service.NewCommentService(discardLogger(), commentRepo, postRepo, &fakePublisher{})

	_, err = svc.CreateComment(context.Background(), &comments.Comment{
		PostID:   1,
		ParentID: &parent.ID,
		Text:     "reply",
	})

	require.ErrorIs(t, err, comments.ErrIncorrectParent)
}

func TestCreateComment_ParentNotFound(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, &fakePublisher{})

	missingParent := 999

	_, err := svc.CreateComment(context.Background(), &comments.Comment{
		PostID:   1,
		ParentID: &missingParent,
		Text:     "reply",
	})

	require.ErrorIs(t, err, comments.ErrCommentNotFound)
}

func TestGetCommentsByPostID_InvalidLimit(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByPostID(context.Background(), 1, 0, 0)

	require.ErrorIs(t, err, comments.ErrIncorrectLimit)
}

func TestGetCommentsByPostID_NegativeOffset(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByPostID(context.Background(), 1, 10, -1)

	require.ErrorIs(t, err, comments.ErrIncorrectOffset)
}

func TestGetCommentsByPostID_InvalidPostID(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByPostID(context.Background(), 0, 10, 0)

	require.ErrorIs(t, err, posts.ErrIncorrectPostId)
}

func TestGetCommentByID_Success(t *testing.T) {
	repo := newFakeCommentRepo()
	created, _ := repo.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: "hi"})
	svc := service.NewCommentService(discardLogger(), repo, newFakePostRepo(), &fakePublisher{})

	c, err := svc.GetCommentByID(context.Background(), created.ID)

	require.NoError(t, err)
	require.Equal(t, created.ID, c.ID)
}

func TestGetCommentByID_InvalidID(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentByID(context.Background(), 0)

	require.ErrorIs(t, err, comments.ErrIncorrectCommentId)
}

func TestGetCommentByID_NotFound(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentByID(context.Background(), 999)

	require.ErrorIs(t, err, comments.ErrCommentNotFound)
}

func TestGetCommentsByParentID_InvalidParentID(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByParentID(context.Background(), 0, 10, 0)

	require.ErrorIs(t, err, comments.ErrIncorrectParent)
}

func TestGetCommentsByParentID_InvalidLimit(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByParentID(context.Background(), 1, 0, 0)

	require.ErrorIs(t, err, comments.ErrIncorrectLimit)
}

func TestGetCommentsByParentID_NegativeOffset(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByParentID(context.Background(), 1, 10, -1)

	require.ErrorIs(t, err, comments.ErrIncorrectOffset)
}

func TestGetCommentsByPostIDs_EmptySlice(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	_, err := svc.GetCommentsByPostIDs(context.Background(), []int{})

	require.ErrorIs(t, err, comments.ErrIncorrectPostIDs)
}

func TestGetCommentsByIDs_EmptySlice(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	result, err := svc.GetCommentsByIDs(context.Background(), []int{})

	require.NoError(t, err)
	require.Empty(t, result)
}

func TestGetCommentsByParentIDs_EmptySlice(t *testing.T) {
	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), newFakePostRepo(), &fakePublisher{})

	result, err := svc.GetCommentsByParentIDs(context.Background(), []int{})

	require.NoError(t, err)
	require.Empty(t, result)
}

func TestCreateComment_NilPublisher(t *testing.T) {
	postRepo := newFakePostRepo()
	postRepo.posts[1] = &posts.Post{ID: 1, CommentsEnabled: true}

	svc := service.NewCommentService(discardLogger(), newFakeCommentRepo(), postRepo, nil)

	_, err := svc.CreateComment(context.Background(), &comments.Comment{PostID: 1, Text: "ok"})

	require.NoError(t, err)
}
