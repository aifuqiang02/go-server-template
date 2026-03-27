package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"

	"go-server-template/internal/config"
	"go-server-template/internal/repository"
	"go-server-template/internal/service"
	transporthttp "go-server-template/internal/transport/http"
)

type App struct {
	Config     config.Config
	DB         *sql.DB
	HTTPServer *transporthttp.Server
}

func Bootstrap(ctx context.Context, cfg config.Config) (*App, error) {
	db, err := repository.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	if err := repository.RunSQLMigrations(ctx, db, cfg.MigrationsDir); err != nil {
		_ = db.Close()
		return nil, err
	}

	articleRepo := repository.NewArticleRepository(db)
	articleSvc := service.NewArticleService(articleRepo)
	httpServer := transporthttp.NewServer(cfg.ListenAddr, cfg.PublicAPIBaseURL, articleSvc)

	return &App{
		Config:     cfg,
		DB:         db,
		HTTPServer: httpServer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	log.Printf("connected to postgres and applied migrations")
	log.Printf("database target: %s", maskDatabaseURL(a.Config.DatabaseURL))
	log.Printf("migrations dir: %s", a.Config.MigrationsDir)
	log.Printf("listen addr: %s", a.Config.ListenAddr)

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.HTTPServer.Start()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return a.HTTPServer.Shutdown(context.Background())
	}
}

func (a *App) Close() error {
	if a.DB == nil {
		return nil
	}
	if err := a.DB.Close(); err != nil {
		return fmt.Errorf("close postgres: %w", err)
	}
	return nil
}

func maskDatabaseURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "invalid-database-url"
	}
	if parsed.User != nil {
		username := parsed.User.Username()
		parsed.User = url.UserPassword(username, "***")
	}
	return parsed.Redacted()
}
