package posts

import "time"

type Post struct {
	ID              int
	AuthorID        int
	Title           string
	Content         string
	CommentsEnabled bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
