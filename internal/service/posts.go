package service

import (
	"Ozon/internal/core/posts"
	"context"
	"log/slog"
	"unicode/utf8"
)

const maxPostTitleLength = 255

type PostService struct {
	log            *slog.Logger
	postRepository posts.Repository
}

func NewPostService(log *slog.Logger, postRepository posts.Repository) *PostService {
	return &PostService{
		log:            log,
		postRepository: postRepository,
	}
}

func (s *PostService) CreatePost(ctx context.Context, post *posts.Post) (*posts.Post, error) {
	msg := "service.post.create_post failed"

	if post == nil {
		s.log.Error(msg, "error", posts.ErrPostIsEmpty)
		return nil, posts.ErrPostIsEmpty
	}

	if post.AuthorID < 1 {
		s.log.Error(msg, "error", posts.ErrIncorrectAuthorId, "author_id", post.AuthorID)
		return nil, posts.ErrIncorrectAuthorId
	}

	if post.Title == "" {
		s.log.Error(msg, "error", posts.ErrPostTitleEmpty)
		return nil, posts.ErrPostTitleEmpty
	}

	if utf8.RuneCountInString(post.Title) > maxPostTitleLength {
		s.log.Error(msg, "error", posts.ErrPostTitleTooLong)
		return nil, posts.ErrPostTitleTooLong
	}

	if post.Content == "" {
		s.log.Error(msg, "error", posts.ErrPostContentEmpty)
		return nil, posts.ErrPostContentEmpty
	}

	created, err := s.postRepository.CreatePost(ctx, post)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	return created, nil
}

func (s *PostService) GetPostByID(ctx context.Context, id int) (*posts.Post, error) {
	msg := "service.post.get_post_by_id failed"

	if id < 1 {
		s.log.Error(msg, "error", posts.ErrIncorrectPostId, "post_id", id)
		return nil, posts.ErrIncorrectPostId
	}

	post, err := s.postRepository.GetPostByID(ctx, id)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	if post == nil {
		s.log.Error(msg, "error", posts.ErrPostNotFound)
		return nil, posts.ErrPostNotFound
	}

	return post, nil
}

func (s *PostService) GetPostsList(ctx context.Context, limit int, offset int) ([]*posts.Post, error) {
	msg := "service.post.get_posts_list failed"

	if limit < 1 {
		s.log.Error(msg, "error", posts.ErrIncorrectLimit, "limit", limit)
		return nil, posts.ErrIncorrectLimit
	}

	if offset < 0 {
		s.log.Error(msg, "error", posts.ErrIncorrectOffset, "offset", offset)
		return nil, posts.ErrIncorrectOffset
	}

	postsList, err := s.postRepository.GetPostList(ctx, limit, offset)
	if err != nil {
		s.log.Error(msg, "error", err, "limit", limit, "offset", offset)
		return nil, err
	}

	return postsList, nil
}

func (s *PostService) SetCommentsEnabled(ctx context.Context, postID int, blocked bool) error {
	msg := "service.post.set_comments_blocked failed"

	if postID < 1 {
		s.log.Error(msg, "error", posts.ErrIncorrectPostId)
		return posts.ErrIncorrectPostId
	}

	err := s.postRepository.SetCommentsEnabled(ctx, postID, blocked)
	if err != nil {
		s.log.Error(msg, "error", err, "post_id", postID)
	}

	return err
}
