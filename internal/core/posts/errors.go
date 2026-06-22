package posts

import "errors"

var (
	ErrPostNotFound = errors.New("post not found")

	ErrPostIsEmpty       = errors.New("post is empty")
	ErrIncorrectAuthorId = errors.New("incorrect author id")
	ErrPostTitleEmpty    = errors.New("post title is empty")
	ErrPostTitleTooLong  = errors.New("post title too long")
	ErrPostContentEmpty  = errors.New("post content is empty")

	ErrIncorrectPostId = errors.New("incorrect post id")
	ErrIncorrectLimit  = errors.New("incorrect limit")
	ErrIncorrectOffset = errors.New("incorrect offset")
)
