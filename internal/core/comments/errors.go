package comments

import "errors"

var (
	ErrCommentIsEmpty = errors.New("comment is empty")

	ErrIncorrectCommentId = errors.New("incorrect comment")
	ErrIncorrectLimit     = errors.New("incorrect limit")
	ErrIncorrectOffset    = errors.New("incorrect offset")
	ErrIncorrectParent    = errors.New("incorrect parent")
	ErrIncorrectPostIDs   = errors.New("incorrect post ids")

	ErrCommentsDisabled = errors.New("comments disabled")

	ErrCommentLimitText = errors.New("comment limit text")

	ErrCommentNotFound = errors.New("comment not found")
)
