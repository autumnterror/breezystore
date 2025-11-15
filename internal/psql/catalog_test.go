package psql

import (
	"breezystore/internal/config"
	"breezystore/internal/views"
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalogPersonalized(t *testing.T) {
	repo, cleanup := setupTestCatalogDB(t)
	defer cleanup()

	ctx := context.Background()

	// Два приложения в одной категории, но с разным embedding
	// cat-app-1: сильный game
	// cat-app-2: слабый game
	app1 := createTestAppWithEmbedding(t, repo,
		"cat-app-1",
		views.CategoryGame,
		4.5,
		map[string]float64{"game": 1.0},
	)

	app2 := createTestAppWithEmbedding(t, repo,
		"cat-app-2",
		views.CategoryGame,
		5.0,
		map[string]float64{"game": 0.1},
	)

	// Пользователь любит игры
	userEmb := views.UserEmbedding{
		Values: map[views.AppCategory]float64{
			views.CategoryGame: 1.0,
		},
	}

	res, err := repo.GetPersonalizedCatalog(ctx, userEmb, 10)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(res), 2)

	// Так как score(cat-app-1) > score(cat-app-2), он должен быть первым
	assert.Equal(t, app1.ID, res[0].ID)
	assert.Equal(t, app2.ID, res[1].ID)
}

func TestCatalogHomepage(t *testing.T) {
	repo, cleanup := setupTestCatalogDB(t)
	defer cleanup()

	ctx := context.Background()

	// Одна секция
	createTestSection(t, repo, "homepage-1", "Recommended", "game")

	// Два приложения
	app1 := createTestAppWithEmbedding(t, repo,
		"h-app-1",
		views.CategoryGame,
		4.5,
		map[string]float64{"game": 0.5},
	)

	app2 := createTestAppWithEmbedding(t, repo,
		"h-app-2",
		views.CategoryGame,
		4.2,
		map[string]float64{"game": 0.2},
	)

	// Привязка к секции с позициями
	createTestSectionApp(t, repo, "homepage-1", app1.ID, 1)
	createTestSectionApp(t, repo, "homepage-1", app2.ID, 2)

	// Без userEmbedding — порядок должен соответствовать position
	res, err := repo.GetHomePage(ctx, views.HomePageRequest{
		UserEmbedding:   nil,
		LimitPerSection: 10,
	})
	require.NoError(t, err)
	require.Len(t, res, 1)

	sec := res[0]
	assert.Equal(t, "homepage-1", sec.ID)
	require.Len(t, sec.Apps, 2)
	assert.Equal(t, app1.ID, sec.Apps[0].ID)
	assert.Equal(t, app2.ID, sec.Apps[1].ID)
}

func TestCatalogFiltered(t *testing.T) {
	repo, cleanup := setupTestCatalogDB(t)
	defer cleanup()

	ctx := context.Background()

	// Игра с высоким рейтингом
	app1 := createTestAppWithEmbedding(t, repo,
		"f-app-1",
		views.CategoryGame,
		4.8,
		map[string]float64{"game": 1.0},
	)

	// Музыка с низким рейтингом
	_ = createTestAppWithEmbedding(t, repo,
		"f-app-2",
		views.CategoryMusic,
		4.1,
		map[string]float64{"music": 1.0},
	)

	req := views.FilteredCatalogRequest{
		Filters: views.CatalogFilters{
			Categories: []views.AppCategory{views.CategoryGame},
			MinRating:  4.5,
			MaxPrice:   0, // игнорится, т.к. цены нет в схеме
			FreeOnly:   false,
		},
		UserEmbedding: views.UserEmbedding{
			Values: map[views.AppCategory]float64{
				views.CategoryGame: 1,
			},
		},
		Limit: 10,
	}

	res, err := repo.GetFilteredCatalog(ctx, req)
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, app1.ID, res[0].ID)
}

//
// ---- SETUP ----
//

func setupTestCatalogDB(t *testing.T) (*Driver, func()) {
	pdb := MustConnect(config.Test())

	cleanup := func() {
		cleanCatalogTables(t, pdb.Driver)
		pdb.Disconnect()
	}

	return NewDriver(pdb.Driver), cleanup
}

func cleanCatalogTables(t *testing.T, db *sql.DB) {
	tables := []string{
		"section_apps",
		"sections",
		"user_favorites",
		"app_images",
		"app_tags",
		"apps",
		"users",
	}

	for _, tbl := range tables {
		_, _ = db.Exec("DELETE FROM " + tbl)
	}
}
