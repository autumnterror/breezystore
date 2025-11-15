package psql

import (
	"breezystore/internal/config"
	"breezystore/internal/views"
	"context"
	"database/sql"
	"errors"

	"time"

	"github.com/autumnterror/breezynotes/pkg/log"
	"github.com/autumnterror/breezynotes/pkg/utils/format"
	_ "github.com/lib/pq"
)

type PostgresDb struct {
	Driver *sql.DB
}

type SqlRepo interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

const (
	waitTime = 3 * time.Second
)

var (
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExist = errors.New("already exist")
)

type Driver struct {
	driver SqlRepo
}

func NewDriver(driver SqlRepo) *Driver {
	return &Driver{
		driver: driver,
	}
}

func MustConnect(cfg *config.Config) *PostgresDb {
	db, err := NewConnect(cfg)
	if err != nil {
		log.Panic(err)
	}
	return db
}

// NewConnect is constructor of PostgresDb. Construct with connection
func NewConnect(cfg *config.Config) (*PostgresDb, error) {
	const op = "psql.NewConnect"

	db, err := sql.Open("postgres", cfg.Uri)
	if err != nil {
		return nil, format.Error(op, err)
	}
	err = db.Ping()
	if err != nil {
		return nil, format.Error(op, err)
	}

	log.Success(op, "Connection to postgresSQL is established")
	return &PostgresDb{Driver: db}, nil
}

func (d *PostgresDb) Disconnect() error {
	const op = "psql.PostgresDb.Disconnect"
	err := d.Driver.Close()
	if err != nil {
		return format.Error(op, err)
	}
	err = d.Driver.Ping()
	if err == nil {
		return format.Error(op, errors.New("failed to disconnect"))
	}

	log.Success(op, "Connection to postgresSQL terminated")
	return nil
}

// Repository — интерфейс для использования в handlers / сервисах.
type Repository interface {
	// ---------- Users ----------
	GetUserByID(ctx context.Context, userID string) (*views.User, error)
	CreateUser(ctx context.Context, user *views.User) error
	UpdateUserEmbedding(ctx context.Context, userID string, embedding views.UserEmbedding) error
	GetUserEmbedding(ctx context.Context, userID string) (*views.UserEmbedding, error)
	UserExists(ctx context.Context, userID string) (bool, error)

	// ---------- Apps ----------
	GetAppByID(ctx context.Context, appID string) (*views.App, error)
	GetAppsByIDs(ctx context.Context, ids []string) ([]views.App, error)
	GetAppsByCategory(ctx context.Context, category views.AppCategory, limit int) ([]views.App, error)
	GetNewApps(ctx context.Context, limit int) ([]views.App, error)
	GetPopularApps(ctx context.Context, limit int) ([]views.App, error)
	GetAppImages(ctx context.Context, appID string) ([]views.AppImage, error)
	GetAppTags(ctx context.Context, appID string) ([]views.AppTag, error)

	// ---------- Sections ----------
	GetSections(ctx context.Context) ([]views.Section, error)
	GetSectionApps(ctx context.Context, sectionID string, limit int) ([]views.App, error)

	// ---------- Favorites ----------
	AddFavorite(ctx context.Context, userID, appID string) error
	RemoveFavorite(ctx context.Context, userID, appID string) error
	IsFavorite(ctx context.Context, userID, appID string) (bool, error)
	GetUserFavorites(ctx context.Context, userID string) ([]views.App, error)

	// ---------- Catalog ----------
	GetPersonalizedCatalog(ctx context.Context, emb views.UserEmbedding, limit int) ([]views.App, error)
	GetHomePage(ctx context.Context, req views.HomePageRequest) ([]views.Section, error)
	GetFilteredCatalog(ctx context.Context, req views.FilteredCatalogRequest) ([]views.App, error)

	DBDryPing(ctx context.Context) error
}

func (d *Driver) DBDryPing(ctx context.Context) error {
	return d.driver.QueryRowContext(ctx, "SELECT 1").Scan(new(int))
}
