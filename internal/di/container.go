package di

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	wbfredis "github.com/wb-go/wbf/redis"
	"go.uber.org/zap"

	httpapi "github.com/KulaginNikita/comment-tree/internal/api/http"
	"github.com/KulaginNikita/comment-tree/internal/config"
	"github.com/KulaginNikita/comment-tree/internal/migrator"
	pgrepo "github.com/KulaginNikita/comment-tree/internal/repository/postgres"
	rediscache "github.com/KulaginNikita/comment-tree/internal/repository/redis"
	"github.com/KulaginNikita/comment-tree/internal/service"
	"github.com/KulaginNikita/comment-tree/pkg/closer"
)

type Container struct {
	Config    *config.Config
	Logger    logger.Logger
	ZapLogger *zap.Logger
	Closer    *closer.Closer
	Postgres  *pgxdriver.Postgres
	Redis     *wbfredis.Client
	Repo      *pgrepo.CommentRepository
	Cache     *rediscache.CommentCache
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
	c.initRedis()
	c.initRepositories()
	c.initServices()
	c.initHTTP()

	return c, nil
}

func (c *Container) initPostgres(_ context.Context) error {
	if err := c.runMigrations(); err != nil {
		return err
	}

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

func (c *Container) runMigrations() error {
	pgCfg, err := pgxpool.ParseConfig(c.Config.Postgres.DSN)
	if err != nil {
		return fmt.Errorf("parse postgres config: %w", err)
	}

	sqlDB := stdlib.OpenDB(*pgCfg.ConnConfig)
	defer sqlDB.Close()

	if err := migrator.NewMigrator(sqlDB, c.Config.Migration.Dir).Up(); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

func (c *Container) initRedis() {
	if c.Config.Redis.Address == "" {
		c.Logger.Info("redis not configured, cache disabled")
		return
	}

	client := wbfredis.New(c.Config.Redis.Address, c.Config.Redis.Password, c.Config.Redis.DB)
	c.Redis = client
	c.Closer.Add("redis", func(_ context.Context) error {
		return client.Close()
	})
}

func (c *Container) initRepositories() {
	c.Repo = pgrepo.NewCommentRepository(c.Postgres)
	if c.Redis != nil {
		c.Cache = rediscache.NewCommentCache(c.Redis, c.Config.Redis.TTL)
	}
}

func (c *Container) initServices() {
	var cache service.CommentCache
	if c.Cache != nil {
		cache = c.Cache
	}
	c.Service = service.NewCommentService(c.Repo, cache, c.Logger)
}

func (c *Container) initHTTP() {
	c.Handler = httpapi.NewHandler(c.Service, c.Logger)
	c.Router = httpapi.NewRouter(c.Handler, c.Config.HTTP.ResponseTimeout, c.Config.HTTP.MaxBodyBytes, c.readiness)
}

func (c *Container) readiness(ctx context.Context) error {
	if err := c.Postgres.Ping(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	if c.Redis != nil {
		if err := c.Redis.Ping(ctx); err != nil {
			return fmt.Errorf("redis: %w", err)
		}
		return nil
	}
	if c.Config.Redis.Address != "" {
		return errors.New("redis: not initialized")
	}
	return nil
}
