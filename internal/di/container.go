package di

import (
	"context"
	"fmt"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	"go.uber.org/zap"

	httpapi "github.com/KulaginNikita/comment-tree/internal/api/http"
	"github.com/KulaginNikita/comment-tree/internal/config"
	pgrepo "github.com/KulaginNikita/comment-tree/internal/repository/postgres"
	"github.com/KulaginNikita/comment-tree/internal/service"
	"github.com/KulaginNikita/comment-tree/pkg/closer"
)

type Container struct {
	Config    *config.Config
	Logger    logger.Logger
	ZapLogger *zap.Logger
	Closer    *closer.Closer
	Postgres  *pgxdriver.Postgres
	Repo      *pgrepo.CommentRepository
	Service   *service.CommentService
	Handler   *httpapi.Handler
	Router    *ginext.Engine
}

func NewContainer(ctx context.Context, cfg *config.Config, log logger.Logger, zapLog *zap.Logger) (*Container, error) {
	c := &Container{
		Config:    cfg,
		Logger:    log,
		ZapLogger: zapLog,
		Closer:    closer.New(zapLog),
	}

	if err := c.initPostgres(ctx); err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}
	c.initRepositories()
	c.initServices()
	c.initHTTP()

	return c, nil
}

func (c *Container) initPostgres(_ context.Context) error {
	pg, err := pgxdriver.New(
		c.Config.Postgres.DSN,
		c.Logger,
		pgxdriver.MaxPoolSize(c.Config.Postgres.MaxPoolSize),
		pgxdriver.MaxConnAttempts(5),
	)
	if err != nil {
		return err
	}

	c.Postgres = pg
	c.Closer.Add("postgres", func(_ context.Context) error {
		pg.Close()
		return nil
	})
	return nil
}

func (c *Container) initRepositories() {
	c.Repo = pgrepo.NewCommentRepository(c.Postgres)
}

func (c *Container) initServices() {
	c.Service = service.NewCommentService(c.Repo, c.Logger)
}

func (c *Container) initHTTP() {
	c.Handler = httpapi.NewHandler(c.Service, c.Logger)
	c.Router = httpapi.NewRouter(c.Handler)
}
