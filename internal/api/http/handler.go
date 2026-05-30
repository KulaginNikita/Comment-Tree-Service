package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/comment-tree/internal/domain"
	"github.com/KulaginNikita/comment-tree/internal/service"
)

type CommentService interface {
	Create(ctx context.Context, in service.CreateInput) (*domain.Comment, error)
	Tree(ctx context.Context, parentID *int64, params domain.PageParams) ([]*domain.CommentNode, error)
	Delete(ctx context.Context, id int64) error
	Search(ctx context.Context, query string, params domain.PageParams) (*domain.SearchResult, error)
}

type Handler struct {
	service CommentService
	logger  logger.Logger
}

func NewHandler(service CommentService, log logger.Logger) *Handler {
	return &Handler{service: service, logger: log}
}

func (h *Handler) Create(c *ginext.Context) {
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body: author and body are required"})
		return
	}

	comment, err := h.service.Create(c.Request.Context(), service.CreateInput{
		ParentID: req.ParentID,
		Author:   req.Author,
		Body:     req.Body,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toCommentResponse(comment))
}

func (h *Handler) Tree(c *ginext.Context) {
	var parentID *int64
	if rawParent := c.Query("parent"); rawParent != "" {
		id, err := strconv.ParseInt(rawParent, 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid parent id"})
			return
		}
		parentID = &id
	}

	tree, err := h.service.Tree(c.Request.Context(), parentID, pageParamsFromQuery(c))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toCommentNodeResponses(tree))
}

func (h *Handler) Delete(c *ginext.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid comment id"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Search(c *ginext.Context) {
	result, err := h.service.Search(c.Request.Context(), c.Query("q"), pageParamsFromQuery(c))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toSearchResponse(result))
}

func (h *Handler) handleError(c *ginext.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrCommentNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "comment not found"})
	case errors.Is(err, domain.ErrInvalidParent):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "parent comment not found"})
	case errors.Is(err, domain.ErrInvalidAuthor),
		errors.Is(err, domain.ErrInvalidBody),
		errors.Is(err, domain.ErrInvalidQuery),
		errors.Is(err, domain.ErrQueryTooLong),
		errors.Is(err, domain.ErrInvalidSort),
		errors.Is(err, domain.ErrInvalidOrder):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	default:
		h.logger.Error("internal error", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}
