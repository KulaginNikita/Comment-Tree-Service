package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type fakeRepo struct {
	nextID  int64
	records map[int64]domain.Comment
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
	out := make([]domain.Comment, 0, len(r.records))
	for _, comment := range r.records {
		out = append(out, comment)
	}
	return out, nil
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

func TestCreateRootAndReply(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nopLogger{})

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

func TestCreateRejectsMissingParent(t *testing.T) {
	repo := newFakeRepo()
	svc := NewCommentService(repo, nopLogger{})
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
