package service

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"context"
	"log/slog"
)

// CommentPublisher — узкий интерфейс паблишера, реализуется *pubsub.CommentBroker.
// Объявлен здесь (а не импортом пакета pubsub в core), чтобы не тащить
// инфраструктурную зависимость в доменный слой и легко подменять в тестах.
type CommentPublisher interface {
	Publish(comment *comments.Comment)
}

type CommentService struct {
	log               *slog.Logger
	commentRepository comments.Repository
	postRepository    posts.Repository
	publisher         CommentPublisher
}

func NewCommentService(
	log *slog.Logger,
	commentRepository comments.Repository,
	postRepository posts.Repository,
	publisher CommentPublisher,
) *CommentService {
	return &CommentService{
		log:               log,
		commentRepository: commentRepository,
		postRepository:    postRepository,
		publisher:         publisher,
	}
}

func (s *CommentService) CreateComment(ctx context.Context, comment *comments.Comment) (*comments.Comment, error) {
	msg := "service.comment.create_comment failed"

	if comment == nil {
		s.log.Error(msg, "error", comments.ErrCommentIsEmpty)
		return nil, comments.ErrCommentIsEmpty
	}

	post, err := s.postRepository.GetPostByID(ctx, comment.PostID)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	if post == nil {
		s.log.Error(msg, "error", posts.ErrPostNotFound)
		return nil, posts.ErrPostNotFound
	}

	if post.CommentsEnabled == false {
		s.log.Error(msg, "error", comments.ErrCommentsDisabled)
		return nil, comments.ErrCommentsDisabled
	}

	if comment.Text == "" {
		s.log.Error(msg, "error", comments.ErrCommentIsEmpty)
		return nil, comments.ErrCommentIsEmpty
	}

	if len(comment.Text) > 2000 {
		s.log.Error(msg, "error", comments.ErrCommentLimitText)
		return nil, comments.ErrCommentLimitText
	}

	if comment.ParentID != nil {
		parent, err := s.commentRepository.GetCommentByID(ctx, *comment.ParentID)

		if err != nil {
			return nil, err
		}

		if parent.PostID != comment.PostID {
			return nil, comments.ErrIncorrectParent
		}
	}

	com, err := s.commentRepository.CreateComment(ctx, comment)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	if s.publisher != nil {
		s.publisher.Publish(com)
	}

	return com, nil
}

func (s *CommentService) GetCommentByID(ctx context.Context, id int) (*comments.Comment, error) {
	msg := "service.comment.get_comment_by_id failed"

	if id < 1 {
		s.log.Error(msg, "error", comments.ErrIncorrectCommentId)
		return nil, comments.ErrIncorrectCommentId
	}

	com, err := s.commentRepository.GetCommentByID(ctx, id)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	if com == nil {
		return nil, comments.ErrCommentNotFound
	}

	return com, nil
}

func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID int, limit int, offset int) ([]*comments.Comment, error) {
	msg := "service.comment.get_comments_by_post_id failed"

	if postID < 1 {
		s.log.Error(msg, "error", posts.ErrIncorrectPostId)
		return nil, posts.ErrIncorrectPostId
	}

	if limit < 1 {
		s.log.Error(msg, "error", comments.ErrIncorrectLimit)
		return nil, comments.ErrIncorrectLimit
	}

	if offset < 0 {
		s.log.Error(msg, "error", comments.ErrIncorrectOffset)
		return nil, comments.ErrIncorrectOffset
	}

	coms, err := s.commentRepository.GetCommentsByPostID(ctx, postID, limit, offset)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	return coms, nil
}

func (s *CommentService) GetCommentsByPostIDs(ctx context.Context, postIDs []int) ([]*comments.Comment, error) {
	msg := "service.comment.get_comments_by_post_ids failed"

	if len(postIDs) < 1 {
		s.log.Error(msg, "error", comments.ErrIncorrectPostIDs)
		return nil, comments.ErrIncorrectPostIDs
	}

	coms, err := s.commentRepository.GetCommentsByPostIDs(ctx, postIDs)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	return coms, nil
}

func (s *CommentService) GetCommentsByIDs(ctx context.Context, ids []int) ([]*comments.Comment, error) {

	if len(ids) == 0 {
		return []*comments.Comment{}, nil
	}

	return s.commentRepository.GetCommentsByIDs(ctx, ids)
}

func (s *CommentService) GetCommentsByParentIDs(ctx context.Context, parentIDs []int) ([]*comments.Comment, error) {
	if len(parentIDs) == 0 {
		return []*comments.Comment{}, nil
	}

	return s.commentRepository.GetCommentsByParentIDs(ctx, parentIDs)
}

func (s *CommentService) GetCommentsByParentID(ctx context.Context, parentID int, limit int, offset int) ([]*comments.Comment, error) {
	msg := "service.comment.get_comments_by_parent_id failed"

	if parentID < 1 {
		s.log.Error(msg, "error", comments.ErrIncorrectParent)
		return nil, comments.ErrIncorrectParent
	}

	if limit < 1 {
		s.log.Error(msg, "error", comments.ErrIncorrectLimit)
		return nil, comments.ErrIncorrectLimit
	}

	if offset < 0 {
		s.log.Error(msg, "error", comments.ErrIncorrectOffset)
		return nil, comments.ErrIncorrectOffset
	}

	coms, err := s.commentRepository.GetCommentsByParentID(ctx, parentID, limit, offset)
	if err != nil {
		s.log.Error(msg, "error", err)
		return nil, err
	}

	return coms, nil
}
