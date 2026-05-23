package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	wbfredis "github.com/wb-go/wbf/redis"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type CommentCache struct {
	client *wbfredis.Client
	ttl    time.Duration
}

func NewCommentCache(client *wbfredis.Client, ttlSeconds int) *CommentCache {
	return &CommentCache{
		client: client,
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}
}

func (c *CommentCache) GetTree(ctx context.Context, key string) ([]*domain.CommentNode, error) {
	raw, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var tree []*domain.CommentNode
	if err := json.Unmarshal([]byte(raw), &tree); err != nil {
		return nil, fmt.Errorf("decode cached tree: %w", err)
	}
	return tree, nil
}

func (c *CommentCache) SetTree(ctx context.Context, key string, tree []*domain.CommentNode) error {
	payload, err := json.Marshal(tree)
	if err != nil {
		return fmt.Errorf("encode cached tree: %w", err)
	}
	return c.client.SetWithExpiration(ctx, key, string(payload), c.ttl)
}

func (c *CommentCache) GetSearch(ctx context.Context, key string) (*domain.SearchResult, error) {
	raw, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var result domain.SearchResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("decode cached search: %w", err)
	}
	return &result, nil
}

func (c *CommentCache) SetSearch(ctx context.Context, key string, result *domain.SearchResult) error {
	payload, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode cached search: %w", err)
	}
	return c.client.SetWithExpiration(ctx, key, string(payload), c.ttl)
}
