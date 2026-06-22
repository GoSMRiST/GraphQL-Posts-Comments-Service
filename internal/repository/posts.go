package repository

import (
	"Ozon/internal/core/posts"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostRepository struct {
	pool *pgxpool.Pool
}

func NewPostRepo(pool *pgxpool.Pool) *PostRepository {
	return &PostRepository{
		pool: pool,
	}
}

func (r *PostRepository) CreatePost(ctx context.Context, post *posts.Post) (*posts.Post, error) {
	strQuery := `
		INSERT INTO posts (author_id, title, content, comments_enabled)
		VALUES ($1, $2, $3, $4)
		RETURNING id, author_id, title, content, comments_enabled, created_at, updated_at
	`

	created := &posts.Post{}

	err := r.pool.QueryRow(ctx, strQuery, post.AuthorID, post.Title, post.Content, post.CommentsEnabled).Scan(
		&created.ID,
		&created.AuthorID,
		&created.Title,
		&created.Content,
		&created.CommentsEnabled,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *PostRepository) GetPostByID(ctx context.Context, id int) (*posts.Post, error) {
	strQuery := `
		SELECT
			id,
			author_id,
			title,
			content,
			comments_enabled,
			created_at,
			updated_at
		FROM posts
		WHERE id = $1
	`

	post := &posts.Post{}

	err := r.pool.QueryRow(ctx, strQuery, id).Scan(
		&post.ID,
		&post.AuthorID,
		&post.Title,
		&post.Content,
		&post.CommentsEnabled,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, posts.ErrPostNotFound
	}

	if err != nil {
		return nil, err
	}

	return post, nil
}

func (r *PostRepository) GetPostList(ctx context.Context, limit int, offset int) ([]*posts.Post, error) {
	strQuery := `
		SELECT 
			id,
			author_id,
			title,
			content,
			comments_enabled,
			created_at,
			updated_at
		FROM posts
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	postsList := make([]*posts.Post, 0)

	rows, err := r.pool.Query(ctx, strQuery, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		post := &posts.Post{}

		err = rows.Scan(
			&post.ID,
			&post.AuthorID,
			&post.Title,
			&post.Content,
			&post.CommentsEnabled,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		postsList = append(postsList, post)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return postsList, nil
}

func (r *PostRepository) SetCommentsEnabled(ctx context.Context, postID int, blocked bool) error {
	strQuery := `
		UPDATE posts
		SET comments_enabled = $1
		WHERE id = $2;
	`

	result, err := r.pool.Exec(ctx, strQuery, blocked, postID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return posts.ErrPostNotFound
	}

	return nil
}
