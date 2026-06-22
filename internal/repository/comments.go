package repository

import (
	"Ozon/internal/core/comments"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CommentRepository struct {
	pool *pgxpool.Pool
}

func NewCommentRepository(pool *pgxpool.Pool) *CommentRepository {
	return &CommentRepository{
		pool: pool,
	}
}

func (r *CommentRepository) CreateComment(ctx context.Context, comment *comments.Comment) (*comments.Comment, error) {
	strQuery := `
		INSERT INTO comments (
		    post_id,
		    parent_id,
		    text,
		    created_at,
 		   updated_at
		)
		VALUES (
		    $1,
		    $2,
		    $3,
		    NOW(),
		    NOW()
		)
		RETURNING
		    id,
		    post_id,
		    parent_id,
		    text,
		    created_at,
		    updated_at;
	`

	com := &comments.Comment{}

	err := r.pool.QueryRow(ctx, strQuery, comment.PostID, comment.ParentID, comment.Text).Scan(
		&com.ID,
		&com.PostID,
		&com.ParentID,
		&com.Text,
		&com.CreatedAt,
		&com.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return com, nil
}

func (r *CommentRepository) GetCommentByID(ctx context.Context, id int) (*comments.Comment, error) {
	strQuery := `
		SELECT
			id,
			post_id,
			parent_id,
			text,
			created_at,
			updated_at
		FROM comments
		WHERE id = $1;
	`

	com := &comments.Comment{}

	err := r.pool.QueryRow(ctx, strQuery, id).Scan(
		&com.ID,
		&com.PostID,
		&com.ParentID,
		&com.Text,
		&com.CreatedAt,
		&com.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, comments.ErrCommentNotFound
	}

	if err != nil {
		return nil, err
	}

	return com, nil
}

func (r *CommentRepository) GetCommentsByPostID(ctx context.Context, postID int, limit int, offset int) ([]*comments.Comment, error) {
	strQuery := `
		SELECT
			id,
			post_id,
			parent_id,
			text,
			created_at,
			updated_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3;
	`

	commentsList := []*comments.Comment{}

	rows, err := r.pool.Query(ctx, strQuery, postID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		com := &comments.Comment{}

		err = rows.Scan(
			&com.ID,
			&com.PostID,
			&com.ParentID,
			&com.Text,
			&com.CreatedAt,
			&com.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		commentsList = append(commentsList, com)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return commentsList, nil
}

func (r *CommentRepository) GetCommentsByPostIDs(ctx context.Context, postIDs []int) ([]*comments.Comment, error) {
	strQuery := `
		SELECT
			id,
			post_id,
			parent_id,
			text,
			created_at,
			updated_at
		FROM comments
		WHERE post_id = ANY($1::int[])
		ORDER BY created_at ASC;
	`

	commentsList := make([]*comments.Comment, 0)

	rows, err := r.pool.Query(ctx, strQuery, postIDs)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		com := &comments.Comment{}

		err = rows.Scan(
			&com.ID,
			&com.PostID,
			&com.ParentID,
			&com.Text,
			&com.CreatedAt,
			&com.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		commentsList = append(commentsList, com)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return commentsList, nil
}

func (r *CommentRepository) GetCommentsByIDs(ctx context.Context, ids []int) ([]*comments.Comment, error) {

	query := `
        SELECT
            id,
            post_id,
            parent_id,
            text,
            created_at,
            updated_at
        FROM comments
        WHERE id = ANY($1::int[])
        ORDER BY created_at ASC;
    `

	rows, err := r.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]*comments.Comment, 0)

	for rows.Next() {
		c := &comments.Comment{}

		err = rows.Scan(
			&c.ID,
			&c.PostID,
			&c.ParentID,
			&c.Text,
			&c.CreatedAt,
			&c.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, c)
	}

	return result, rows.Err()
}

func (r *CommentRepository) GetCommentsByParentID(ctx context.Context, parentID int, limit int, offset int) ([]*comments.Comment, error) {
	strQuery := `
		SELECT 
		    id,
		    post_id,
		    parent_id,
		    text,
		    created_at,
		    updated_at
		FROM comments
		WHERE parent_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3;
	`

	commentsList := []*comments.Comment{}

	rows, err := r.pool.Query(ctx, strQuery, parentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		com := &comments.Comment{}

		err = rows.Scan(
			&com.ID,
			&com.PostID,
			&com.ParentID,
			&com.Text,
			&com.CreatedAt,
			&com.UpdatedAt)
		if err != nil {
			return nil, err
		}

		commentsList = append(commentsList, com)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return commentsList, nil
}

func (r *CommentRepository) GetCommentsByParentIDs(ctx context.Context, parentIDs []int) ([]*comments.Comment, error) {
	strQuery := `
		SELECT
		    id,
		    post_id,
		    parent_id,
		    text,
		    created_at,
		    updated_at
		FROM comments
		WHERE parent_id = ANY($1::int[])
		ORDER BY created_at ASC;
	`

	commentsList := make([]*comments.Comment, 0)

	rows, err := r.pool.Query(ctx, strQuery, parentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		com := &comments.Comment{}

		err = rows.Scan(
			&com.ID,
			&com.PostID,
			&com.ParentID,
			&com.Text,
			&com.CreatedAt,
			&com.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		commentsList = append(commentsList, com)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return commentsList, nil
}
