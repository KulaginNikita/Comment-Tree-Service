package domain

import "time"

type Comment struct {
	ID        int64
	ParentID  *int64
	Author    string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CommentNode struct {
	Comment
	Children []*CommentNode
}

type SortField string

const (
	SortCreatedAt SortField = "created_at"
	SortUpdatedAt SortField = "updated_at"
)

type SortOrder string

const (
	OrderAsc  SortOrder = "asc"
	OrderDesc SortOrder = "desc"
)

type PageParams struct {
	Page  int
	Limit int
	Sort  SortField
	Order SortOrder
}

type SearchResult struct {
	Items []Comment
	Total int
	Page  int
	Limit int
}

type TreeResult struct {
	Items   []*CommentNode
	Total   int
	Page    int
	Limit   int
	HasNext bool
}
