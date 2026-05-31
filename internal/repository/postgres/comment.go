package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/KulaginNikita/comment-tree/internal/domain"
)

type CommentRepository struct {
	pg *pgxdriver.Postgres
}

func NewCommentRepository(pg *pgxdriver.Postgres) *CommentRepository {
	return &CommentRepository{pg: pg}
}

func (r *CommentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	sql, args, err := r.pg.Insert("comments").
		Columns("parent_id", "author", "body").
		Values(comment.ParentID, comment.Author, comment.Body).
		Suffix("RETURNING id, created_at, updated_at").
		ToSql()
	if err != nil {
		return fmt.Errorf("build insert comment query: %w", err)
	}

	if err := r.pg.QueryRow(ctx, sql, args...).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt); err != nil {
		if isForeignKeyViolation(err) {
			return domain.ErrInvalidParent
		}
		return fmt.Errorf("insert comment: %w", err)
	}
	return nil
}

func (r *CommentRepository) GetByID(ctx context.Context, id int64) (*domain.Comment, error) {
	sql, args, err := r.pg.Select("id", "parent_id", "author", "body", "created_at", "updated_at").
		From("comments").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get comment query: %w", err)
	}

	comment, err := scanComment(r.pg.QueryRow(ctx, sql, args...))
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (r *CommentRepository) ListTree(ctx context.Context, parentID *int64, params domain.PageParams) ([]domain.Comment, error) {
	if parentID != nil {
		return r.listSubtree(ctx, *parentID)
	}
	return r.listRootPageTree(ctx, params)
}

func (r *CommentRepository) listSubtree(ctx context.Context, parentID int64) ([]domain.Comment, error) {
	const q = `
		WITH RECURSIVE tree AS (
			SELECT id, parent_id, author, body, created_at, updated_at, ARRAY[id] AS path
			FROM comments
			WHERE id = $1

			UNION ALL

			SELECT c.id, c.parent_id, c.author, c.body, c.created_at, c.updated_at, tree.path || c.id
			FROM comments c
			JOIN tree ON c.parent_id = tree.id
		)
		SELECT id, parent_id, author, body, created_at, updated_at
		FROM tree
		ORDER BY path ASC
	`
	rows, err := r.pg.Query(ctx, q, parentID)
	if err != nil {
		return nil, fmt.Errorf("query subtree: %w", err)
	}
	defer rows.Close()

	comments, err := scanComments(rows)
	if err != nil {
		return nil, err
	}
	if len(comments) == 0 {
		return nil, domain.ErrCommentNotFound
	}
	return comments, nil
}

func (r *CommentRepository) listRootPageTree(ctx context.Context, params domain.PageParams) ([]domain.Comment, error) {
	sortColumn := sortColumn(params.Sort)
	order := string(params.Order)
	offset := (params.Page - 1) * params.Limit

	q := fmt.Sprintf(`
		WITH RECURSIVE roots AS (
			SELECT id
			FROM comments
			WHERE parent_id IS NULL
			ORDER BY %s %s, id %s
			LIMIT $1 OFFSET $2
		), tree AS (
			SELECT c.id, c.parent_id, c.author, c.body, c.created_at, c.updated_at, ARRAY[c.id] AS path
			FROM comments c
			JOIN roots r ON r.id = c.id

			UNION ALL

			SELECT c.id, c.parent_id, c.author, c.body, c.created_at, c.updated_at, tree.path || c.id
			FROM comments c
			JOIN tree ON c.parent_id = tree.id
		)
		SELECT id, parent_id, author, body, created_at, updated_at
		FROM tree
		ORDER BY path ASC
	`, sortColumn, order, order)

	rows, err := r.pg.Query(ctx, q, params.Limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query root page tree: %w", err)
	}
	defer rows.Close()

	return scanComments(rows)
}

func (r *CommentRepository) CountRoots(ctx context.Context) (int, error) {
	sql, args, err := r.pg.Select("COUNT(*)").
		From("comments").
		Where("parent_id IS NULL").
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count roots query: %w", err)
	}

	var count int
	if err := r.pg.QueryRow(ctx, sql, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count root comments: %w", err)
	}
	return count, nil
}

func (r *CommentRepository) DeleteSubtree(ctx context.Context, id int64) error {
	sql, args, err := r.pg.Delete("comments").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete comment query: %w", err)
	}

	tag, err := r.pg.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("delete comment subtree: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCommentNotFound
	}
	return nil
}

func (r *CommentRepository) Search(ctx context.Context, query string, params domain.PageParams) ([]domain.Comment, int, error) {
	sortColumn := sortColumn(params.Sort)
	order := string(params.Order)
	offset := (params.Page - 1) * params.Limit

	var total int
	if err := r.pg.QueryRow(ctx,
		`SELECT COUNT(*) FROM comments WHERE search_vector @@ plainto_tsquery('simple', $1)`,
		query,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count search comments: %w", err)
	}

	q := fmt.Sprintf(`
		SELECT id, parent_id, author, body, created_at, updated_at
		FROM comments
		WHERE search_vector @@ plainto_tsquery('simple', $1)
		ORDER BY %s %s, id %s
		LIMIT $2 OFFSET $3
	`, sortColumn, order, order)

	rows, err := r.pg.Query(ctx, q, query, params.Limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query search comments: %w", err)
	}
	defer rows.Close()

	comments, err := scanComments(rows)
	if err != nil {
		return nil, 0, err
	}
	return comments, total, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanComment(scanner scanner) (*domain.Comment, error) {
	var comment domain.Comment
	if err := scanner.Scan(
		&comment.ID,
		&comment.ParentID,
		&comment.Author,
		&comment.Body,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCommentNotFound
		}
		return nil, fmt.Errorf("scan comment: %w", err)
	}
	return &comment, nil
}

func scanComments(rows pgx.Rows) ([]domain.Comment, error) {
	var comments []domain.Comment
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, *comment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate comments: %w", err)
	}
	return comments, nil
}

func sortColumn(sort domain.SortField) string {
	switch sort {
	case domain.SortUpdatedAt:
		return "updated_at"
	default:
		return "created_at"
	}
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
