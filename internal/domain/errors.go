package domain

import "errors"

var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrInvalidAuthor   = errors.New("author is required and must be at most 80 characters")
	ErrInvalidBody     = errors.New("comment body is required and must be at most 5000 characters")
	ErrInvalidParent   = errors.New("parent comment not found")
	ErrInvalidQuery    = errors.New("search query is required")
	ErrInvalidSort     = errors.New("invalid sort field")
	ErrInvalidOrder    = errors.New("invalid sort order")
)
