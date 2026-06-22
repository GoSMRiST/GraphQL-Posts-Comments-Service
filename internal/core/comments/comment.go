package comments

import "time"

type Comment struct {
	ID        int
	PostID    int
	ParentID  *int
	Text      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
