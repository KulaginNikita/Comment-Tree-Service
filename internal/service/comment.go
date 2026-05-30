package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
	maxAuthorLen = 80
	maxBodyLen   = 5000
	maxQueryLen  = 200
)

type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id int64) (*domain.Comment, error)
	ListTree(ctx context.Context, parentID *int64, params domain.PageParams) ([]domain.Comment, error)
	DeleteSubtree(ctx context.Context, id int64) error
	Search(ctx context.Context, query string, params domain.PageParams) ([]domain.Comment, int, error)
}

type CommentCache interface {
	GetTree(ctx context.Context, key string) ([]*domain.CommentNode, error)
	SetTree(ctx context.Context, key string, tree []*domain.CommentNode) error
	GetSearch(ctx context.Context, key string) (*domain.SearchResult, error)
	SetSearch(ctx context.Context, key string, result *domain.SearchResult) error
}

type CreateInput struct {
	ParentID *int64
	Author   string
	Body     string
}

type CommentService struct {
	repo         CommentRepository
	cache        CommentCache
	cacheVersion atomic.Uint64
	logger       logger.Logger
}

func NewCommentService(repo CommentRepository, cache CommentCache, log logger.Logger) *CommentService {
	s := &CommentService{repo: repo, cache: cache, logger: log}
	s.cacheVersion.Store(1)
	return s
}

func (s *CommentService) Create(ctx context.Context, in CreateInput) (*domain.Comment, error) {
	author := strings.TrimSpace(in.Author)
	body := strings.TrimSpace(in.Body)

	if author == "" || len([]rune(author)) > maxAuthorLen {
		return nil, domain.ErrInvalidAuthor
	}
	if body == "" || len([]rune(body)) > maxBodyLen {
		return nil, domain.ErrInvalidBody
	}

	if in.ParentID != nil {
		if _, err := s.repo.GetByID(ctx, *in.ParentID); err != nil {
			if errors.Is(err, domain.ErrCommentNotFound) {
				return nil, domain.ErrInvalidParent
			}
			return nil, err
		}
	}

	comment := &domain.Comment{
		ParentID: in.ParentID,
		Author:   author,
		Body:     body,
	}
	if err := s.repo.Create(ctx, comment); err != nil {
		return nil, err
	}
	s.invalidateCache()
	return comment, nil
}

func (s *CommentService) Tree(ctx context.Context, parentID *int64, params domain.PageParams) ([]*domain.CommentNode, error) {
	params, err := normalizePageParams(params)
	if err != nil {
		return nil, err
	}

	cacheKey := s.treeCacheKey(parentID, params)
	if s.cache != nil {
		if tree, err := s.cache.GetTree(ctx, cacheKey); err == nil && tree != nil {
			return tree, nil
		}
	}

	comments, err := s.repo.ListTree(ctx, parentID, params)
	if err != nil {
		return nil, err
	}
	tree := buildTree(comments)
	sortTree(tree, params)

	if s.cache != nil {
		if err := s.cache.SetTree(ctx, cacheKey, tree); err != nil {
			s.logger.Warn("failed to cache comment tree", "error", err)
		}
	}
	return tree, nil
}

func (s *CommentService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.DeleteSubtree(ctx, id); err != nil {
		return err
	}
	s.invalidateCache()
	return nil
}

func (s *CommentService) Search(ctx context.Context, query string, params domain.PageParams) (*domain.SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, domain.ErrInvalidQuery
	}
	if len([]rune(query)) > maxQueryLen {
		return nil, domain.ErrQueryTooLong
	}

	params, err := normalizePageParams(params)
	if err != nil {
		return nil, err
	}

	cacheKey := s.searchCacheKey(query, params)
	if s.cache != nil {
		if result, err := s.cache.GetSearch(ctx, cacheKey); err == nil && result != nil {
			return result, nil
		}
	}

	items, total, err := s.repo.Search(ctx, query, params)
	if err != nil {
		return nil, err
	}

	result := &domain.SearchResult{
		Items: items,
		Total: total,
		Page:  params.Page,
		Limit: params.Limit,
	}

	if s.cache != nil {
		if err := s.cache.SetSearch(ctx, cacheKey, result); err != nil {
			s.logger.Warn("failed to cache comment search", "error", err)
		}
	}

	return result, nil
}

func (s *CommentService) invalidateCache() {
	s.cacheVersion.Add(1)
}

func (s *CommentService) treeCacheKey(parentID *int64, params domain.PageParams) string {
	parent := "root"
	if parentID != nil {
		parent = strconv.FormatInt(*parentID, 10)
	}
	return fmt.Sprintf("comment_tree:v%d:tree:%s:%d:%d:%s:%s",
		s.cacheVersion.Load(),
		parent,
		params.Page,
		params.Limit,
		params.Sort,
		params.Order,
	)
}

func (s *CommentService) searchCacheKey(query string, params domain.PageParams) string {
	return fmt.Sprintf("comment_tree:v%d:search:%s:%d:%d:%s:%s",
		s.cacheVersion.Load(),
		query,
		params.Page,
		params.Limit,
		params.Sort,
		params.Order,
	)
}

func normalizePageParams(params domain.PageParams) (domain.PageParams, error) {
	if params.Page <= 0 {
		params.Page = defaultPage
	}
	if params.Limit <= 0 {
		params.Limit = defaultLimit
	}
	if params.Limit > maxLimit {
		params.Limit = maxLimit
	}
	if params.Sort == "" {
		params.Sort = domain.SortCreatedAt
	}
	if params.Order == "" {
		params.Order = domain.OrderDesc
	}

	switch params.Sort {
	case domain.SortCreatedAt, domain.SortUpdatedAt:
	default:
		return params, domain.ErrInvalidSort
	}

	switch params.Order {
	case domain.OrderAsc, domain.OrderDesc:
	default:
		return params, domain.ErrInvalidOrder
	}

	return params, nil
}

func buildTree(comments []domain.Comment) []*domain.CommentNode {
	nodes := make(map[int64]*domain.CommentNode, len(comments))
	roots := make([]*domain.CommentNode, 0)

	for _, comment := range comments {
		copy := comment
		nodes[comment.ID] = &domain.CommentNode{Comment: copy}
	}

	for _, comment := range comments {
		node := nodes[comment.ID]
		if comment.ParentID == nil {
			roots = append(roots, node)
			continue
		}

		parent, ok := nodes[*comment.ParentID]
		if !ok {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}

	return roots
}

func sortTree(nodes []*domain.CommentNode, params domain.PageParams) {
	sort.SliceStable(nodes, func(i, j int) bool {
		left := nodes[i].CreatedAt
		right := nodes[j].CreatedAt
		switch params.Sort {
		case domain.SortUpdatedAt:
			left = nodes[i].UpdatedAt
			right = nodes[j].UpdatedAt
		}

		if left.Equal(right) {
			if params.Order == domain.OrderDesc {
				return nodes[i].ID > nodes[j].ID
			}
			return nodes[i].ID < nodes[j].ID
		}

		if params.Order == domain.OrderDesc {
			return left.After(right)
		}
		return left.Before(right)
	})

	for _, node := range nodes {
		sortTree(node.Children, params)
	}
}
