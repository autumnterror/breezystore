package psql

import (
	"breezystore/internal/config"
	"breezystore/internal/views"
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppsOperations(t *testing.T) {
	repo, cleanup := setupTestAppsDB(t)
	defer cleanup()

	ctx := context.Background()

	//
	// Создаём тестовые приложения с embedding
	//
	app1 := createTestAppWithEmbedding(t, repo,
		"app-1",
		views.CategoryGame,
		4.8,
		map[string]float64{"game": 0.9},
	)

	app2 := createTestAppWithEmbedding(t, repo,
		"app-2",
		views.CategoryMusic,
		4.3,
		map[string]float64{"music": 0.7},
	)

	_ = createTestAppWithEmbedding(t, repo,
		"app-3",
		views.CategoryGame,
		4.9,
		map[string]float64{"game": 0.5},
	)

	// Добавляем изображения
	createTestImage(t, repo, "img-1", app1.ID)
	createTestImage(t, repo, "img-2", app1.ID)

	// Добавляем теги
	createTestTag(t, repo, app1.ID, "offline")
	createTestTag(t, repo, app1.ID, "ai_powered")

	// ----------- TESTS -----------

	t.Run("get app by id", func(t *testing.T) {
		app, err := repo.GetAppByID(ctx, app1.ID)
		require.NoError(t, err)
		require.NotNil(t, app)

		assert.Equal(t, app1.ID, app.ID)
		assert.Len(t, app.Images, 2)
		assert.Len(t, app.Tags, 2)
		assert.Equal(t, 0.9, app.Embedding[views.CategoryGame])
	})

	t.Run("get apps by ids", func(t *testing.T) {
		apps, err := repo.GetAppsByIDs(ctx, []string{app1.ID, app2.ID})
		require.NoError(t, err)
		require.Len(t, apps, 2)

		// Проверяем embedding
		for _, a := range apps {
			if a.ID == app2.ID {
				assert.Equal(t, 0.7, a.Embedding[views.CategoryMusic])
			}
		}
	})

	t.Run("get apps by category", func(t *testing.T) {
		apps, err := repo.GetAppsByCategory(ctx, views.CategoryGame, 10)
		require.NoError(t, err)

		require.Len(t, apps, 2)

		// сортировка по Rating DESC
		assert.Equal(t, 4.9, apps[0].Rating)
		assert.Equal(t, 4.8, apps[1].Rating)
	})

	t.Run("get popular apps", func(t *testing.T) {
		apps, err := repo.GetPopularApps(ctx, 2)
		require.NoError(t, err)
		require.Len(t, apps, 2)

		assert.GreaterOrEqual(t, apps[0].Rating, apps[1].Rating)
	})

	t.Run("get new apps", func(t *testing.T) {
		apps, err := repo.GetNewApps(ctx, 3)
		require.NoError(t, err)
		require.Len(t, apps, 3)

		// created_at уникален → порядок стабильный
		assert.Equal(t, "app-3", apps[0].ID)
	})
}

//
// ---------- TEST SETUP HELPERS ----------
//

func setupTestAppsDB(t *testing.T) (*Driver, func()) {
	pdb := MustConnect(config.Test())

	cleanup := func() {
		cleanAppTables(t, pdb.Driver)
		pdb.Disconnect()
	}

	return NewDriver(pdb.Driver), cleanup
}

func cleanAppTables(t *testing.T, db *sql.DB) {
	tables := []string{
		"user_favorites",
		"app_images",
		"app_tags",
		"apps",
	}

	for _, tbl := range tables {
		_, _ = db.Exec("DELETE FROM " + tbl)
	}
}

//
// ----------- INSERT HELPERS -----------
//

func createTestAppWithEmbedding(
	t *testing.T,
	repo *Driver,
	id string,
	category views.AppCategory,
	rating float64,
	embedding map[string]float64,
) views.App {

	embJSON, _ := json.Marshal(embedding)

	query := `
		INSERT INTO apps (id, name, description, icon_small, icon_large, category,
		                  developer_name, age_rating, apk_url, rating, embedding, created_at)
		VALUES ($1, $2, $3, '', '', $4, 'Dev', 3, 'url.apk', $5, $6, $7)
	`

	_, err := repo.driver.ExecContext(
		context.Background(),
		query,
		id,
		"Test App "+id,
		"Description for "+id,
		category,
		rating,
		embJSON,
		time.Now().UnixNano(),
	)
	require.NoError(t, err)

	// force order stability
	time.Sleep(1 * time.Millisecond)

	return views.App{ID: id}
}

func createTestImage(t *testing.T, repo *Driver, id, appID string) {
	query := `
		INSERT INTO app_images (id, app_id, url, description, created_at)
		VALUES ($1, $2, 'img-url', 'desc', $3)
	`
	_, err := repo.driver.ExecContext(context.Background(), query, id, appID, time.Now().UnixNano())
	require.NoError(t, err)
}

func createTestTag(t *testing.T, repo *Driver, appID, tag string) {
	query := `
		INSERT INTO app_tags (app_id, tag, created_at)
		VALUES ($1, $2, $3)
	`
	_, err := repo.driver.ExecContext(context.Background(), query, appID, tag, time.Now().UnixNano())
	require.NoError(t, err)
}
