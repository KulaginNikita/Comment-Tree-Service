package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	wbfredis "github.com/wb-go/wbf/redis"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type CommentCache struct {
	client *wbfredis.Client
	ttl    time.Duration
}

const versionKey = "comment_tree:cache_version"

func NewCommentCache(client *wbfredis.Client, ttlSeconds int) *CommentCache {
	return &CommentCache{
		client: client,
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}
}

func (c *CommentCache) Version(ctx context.Context) (uint64, error) {
	raw, err := c.client.Get(ctx, versionKey)
	if err != nil {
		if err := c.client.Set(ctx, versionKey, 1); err != nil {
			return 0, err
		}
		return 1, nil
	}

	version, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse cache version: %w", err)
	}
	return version, nil
}

func (c *CommentCache) IncrementVersion(ctx context.Context) error {
	return c.client.Incr(ctx, versionKey).Err()
}

func (c *CommentCache) GetTree(ctx context.Context, key string) (*domain.TreeResult, error) {
	raw, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var result domain.TreeResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("decode cached tree: %w", err)
	}
	return &result, nil
}

func (c *CommentCache) SetTree(ctx context.Context, key string, result *domain.TreeResult) error {
	payload, err := json.Marshal(result)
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
