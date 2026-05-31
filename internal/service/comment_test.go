package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type fakeRepo struct {
	nextID        int64
	listTreeCalls int
	records       map[int64]domain.Comment
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		nextID:  1,
		records: make(map[int64]domain.Comment),
	}
}

func (r *fakeRepo) Create(_ context.Context, comment *domain.Comment) error {
	now := time.Now()
	comment.ID = r.nextID
	r.nextID++
	comment.CreatedAt = now
	comment.UpdatedAt = now
	r.records[comment.ID] = *comment
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id int64) (*domain.Comment, error) {
	comment, ok := r.records[id]
	if !ok {
		return nil, domain.ErrCommentNotFound
	}
	return &comment, nil
}

func (r *fakeRepo) ListTree(context.Context, *int64, domain.PageParams) ([]domain.Comment, error) {
	r.listTreeCalls++
	out := make([]domain.Comment, 0, len(r.records))
	for _, comment := range r.records {
		out = append(out, comment)
	}
	return out, nil
}

func (r *fakeRepo) CountRoots(context.Context) (int, error) {
	count := 0
	for _, comment := range r.records {
		if comment.ParentID == nil {
			count++
		}
	}
	return count, nil
}

func (r *fakeRepo) DeleteSubtree(_ context.Context, id int64) error {
	if _, ok := r.records[id]; !ok {
		return domain.ErrCommentNotFound
	}
	delete(r.records, id)
	return nil
}

func (r *fakeRepo) Search(context.Context, string, domain.PageParams) ([]domain.Comment, int, error) {
	return nil, 0, nil
}

type fakeCache struct {
	version uint64
	trees   map[string]*domain.TreeResult
}

func newFakeCache() *fakeCache {
	return &fakeCache{
		version: 1,
		trees:   make(map[string]*domain.TreeResult),
	}
}

func (c *fakeCache) Version(context.Context) (uint64, error) {
	return c.version, nil
}

func (c *fakeCache) IncrementVersion(context.Context) error {
	c.version++
	return nil
}

func (c *fakeCache) GetTree(_ context.Context, key string) (*domain.TreeResult, error) {
	tree, ok := c.trees[key]
	if !ok {
		return nil, domain.ErrCommentNotFound
	}
	return tree, nil
}

func (c *fakeCache) SetTree(_ context.Context, key string, result *domain.TreeResult) error {
	c.trees[key] = result
	return nil
}

func (c *fakeCache) GetSearch(context.Context, string) (*domain.SearchResult, error) {
	return nil, domain.ErrCommentNotFound
}

func (c *fakeCache) SetSearch(context.Context, string, *domain.SearchResult) error {
	return nil
}

func TestCreateRootAndReply(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nil, nopLogger{})

	root, err := svc.Create(context.Background(), CreateInput{Author: "Nikita", Body: "Root"})
	if err != nil {
		t.Fatalf("create root: %v", err)
	}

	reply, err := svc.Create(context.Background(), CreateInput{
		ParentID: &root.ID,
		Author:   "Alex",
		Body:     "Reply",
	})
	if err != nil {
		t.Fatalf("create reply: %v", err)
	}
	if reply.ParentID == nil || *reply.ParentID != root.ID {
		t.Fatalf("reply parent = %v, want %d", reply.ParentID, root.ID)
	}
}

func TestTreeUsesCacheAndCreateInvalidatesIt(t *testing.T) {
	repo := newFakeRepo()
	cache := newFakeCache()
	svc := NewCommentService(repo, cache, nopLogger{})

	if _, err := svc.Create(context.Background(), CreateInput{Author: "Nikita", Body: "Root"}); err != nil {
		t.Fatalf("create root: %v", err)
	}

	if _, err := svc.Tree(context.Background(), nil, domain.PageParams{}); err != nil {
		t.Fatalf("first tree: %v", err)
	}
	if _, err := svc.Tree(context.Background(), nil, domain.PageParams{}); err != nil {
		t.Fatalf("second tree: %v", err)
	}
	if repo.listTreeCalls != 1 {
		t.Fatalf("ListTree calls before invalidation = %d, want 1", repo.listTreeCalls)
	}

	if _, err := svc.Create(context.Background(), CreateInput{Author: "Alex", Body: "Reply"}); err != nil {
		t.Fatalf("create second comment: %v", err)
	}
	if _, err := svc.Tree(context.Background(), nil, domain.PageParams{}); err != nil {
		t.Fatalf("tree after invalidation: %v", err)
	}
	if repo.listTreeCalls != 2 {
		t.Fatalf("ListTree calls after invalidation = %d, want 2", repo.listTreeCalls)
	}
}

func TestTreeReturnsPaginationMetadata(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nil, nopLogger{})

	for i := 0; i < 3; i++ {
		if _, err := svc.Create(context.Background(), CreateInput{Author: "Nikita", Body: "Root"}); err != nil {
			t.Fatalf("create root: %v", err)
		}
	}

	result, err := svc.Tree(context.Background(), nil, domain.PageParams{Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("tree: %v", err)
	}
	if result.Page != 1 || result.Limit != 2 || result.Total != 3 || !result.HasNext {
		t.Fatalf("pagination = page:%d limit:%d total:%d hasNext:%v, want 1/2/3/true",
			result.Page, result.Limit, result.Total, result.HasNext)
	}
}

func TestCreateRejectsMissingParent(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nil, nopLogger{})
	missingID := int64(404)

	_, err := svc.Create(context.Background(), CreateInput{
		ParentID: &missingID,
		Author:   "Nikita",
		Body:     "Reply",
	})
	if !errors.Is(err, domain.ErrInvalidParent) {
		t.Fatalf("error = %v, want ErrInvalidParent", err)
	}
}

func TestSearchRejectsLongQuery(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nil, nopLogger{})

	_, err := svc.Search(context.Background(), strings.Repeat("x", maxQueryLen+1), domain.PageParams{})
	if !errors.Is(err, domain.ErrQueryTooLong) {
		t.Fatalf("error = %v, want ErrQueryTooLong", err)
	}
}

func TestBuildTree(t *testing.T) {
	parentID := int64(1)
	childID := int64(2)
	nodes := buildTree([]domain.Comment{
		{ID: parentID, Author: "A", Body: "root"},
		{ID: childID, ParentID: &parentID, Author: "B", Body: "child"},
		{ID: 3, ParentID: &childID, Author: "C", Body: "nested"},
	})

	if len(nodes) != 1 {
		t.Fatalf("roots = %d, want 1", len(nodes))
	}
	if len(nodes[0].Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(nodes[0].Children))
	}
	if len(nodes[0].Children[0].Children) != 1 {
		t.Fatalf("nested children = %d, want 1", len(nodes[0].Children[0].Children))
	}
}

type nopLogger struct{}

func (nopLogger) Debug(string, ...any)                                           {}
func (nopLogger) Info(string, ...any)                                            {}
func (nopLogger) Warn(string, ...any)                                            {}
func (nopLogger) Error(string, ...any)                                           {}
func (nopLogger) Debugw(string, ...any)                                          {}
func (nopLogger) Infow(string, ...any)                                           {}
func (nopLogger) Warnw(string, ...any)                                           {}
func (nopLogger) Errorw(string, ...any)                                          {}
func (n nopLogger) Ctx(context.Context) logger.Logger                            { return n }
func (n nopLogger) With(...any) logger.Logger                                    { return n }
func (n nopLogger) WithGroup(string) logger.Logger                               { return n }
func (nopLogger) LogRequest(context.Context, string, string, int, time.Duration) {}
func (nopLogger) Log(logger.Level, string, ...logger.Attr)                       {}
func (nopLogger) LogAttrs(context.Context, logger.Level, string, ...logger.Attr) {}
