package http

import (
	"strconv"
	"time"

	"github.com/wb-go/wbf/ginext"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type CreateCommentRequest struct {
	ParentID *int64 `json:"parent_id,omitempty"`
	Author   string `json:"author" binding:"required"`
	Body     string `json:"body" binding:"required"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type CommentResponse struct {
	ID        int64     `json:"id"`
	ParentID  *int64    `json:"parent_id,omitempty"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentNodeResponse struct {
	ID        int64                  `json:"id"`
	ParentID  *int64                 `json:"parent_id,omitempty"`
	Author    string                 `json:"author"`
	Body      string                 `json:"body"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Children  []*CommentNodeResponse `json:"children,omitempty"`
}

type SearchResponse struct {
	Items []CommentResponse `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

type TreeResponse struct {
	Items   []*CommentNodeResponse `json:"items"`
	Total   int                    `json:"total"`
	Page    int                    `json:"page"`
	Limit   int                    `json:"limit"`
	HasNext bool                   `json:"has_next"`
}

func pageParamsFromQuery(c *ginext.Context) domain.PageParams {
	page := parsePositiveInt(c.Query("page"), 1)
	limit := parsePositiveInt(c.Query("limit"), 20)
	sort := domain.SortField(c.DefaultQuery("sort", string(domain.SortCreatedAt)))
	order := domain.SortOrder(c.DefaultQuery("order", string(domain.OrderDesc)))

	return domain.PageParams{
		Page:  page,
		Limit: limit,
		Sort:  sort,
		Order: order,
	}
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
