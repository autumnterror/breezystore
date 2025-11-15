package psql

import (
	"breezystore/internal/config"
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSectionsOperations(t *testing.T) {
	repo, cleanup := setupTestSectionsDB(t)
	defer cleanup()

	ctx := context.Background()

	// Создаём тестовые приложения (используем createTestApp из apps_test.go!)
	app1 := createTestAppWithEmbedding(t, repo, "s-app-1", "game", 4.5, map[string]float64{})
	app2 := createTestAppWithEmbedding(t, repo, "s-app-2", "music", 4.1, map[string]float64{})
	app3 := createTestAppWithEmbedding(t, repo, "s-app-3", "game", 4.7, map[string]float64{})

	// Создаем секции
	createTestSection(t, repo, "section-1", "Recommended", "game")
	createTestSection(t, repo, "section-2", "Top Music", "music")

	// Привязываем приложения к section-1
	createTestSectionApp(t, repo, "section-1", app1.ID, 1)
	createTestSectionApp(t, repo, "section-1", app3.ID, 2)

	// Привязываем приложения к section-2
	createTestSectionApp(t, repo, "section-2", app2.ID, 1)

	t.Run("get sections list", func(t *testing.T) {
		sections, err := repo.GetSections(ctx)
		assert.NoError(t, err)
		assert.Len(t, sections, 2)
	})

	t.Run("get apps for section-1", func(t *testing.T) {
		apps, err := repo.GetSectionApps(ctx, "section-1", 10)
		assert.NoError(t, err)

		require.Len(t, apps, 2)
		assert.Equal(t, "s-app-1", apps[0].ID)
		assert.Equal(t, "s-app-3", apps[1].ID)
	})

	t.Run("get apps for empty section", func(t *testing.T) {
		apps, err := repo.GetSectionApps(ctx, "empty-section", 10)
		assert.NoError(t, err)
		assert.Len(t, apps, 0)
	})
}

//
// ---- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ----
//

func setupTestSectionsDB(t *testing.T) (*Driver, func()) {
	pdb := MustConnect(config.Test())

	cleanup := func() {
		cleanSectionTables(t, pdb.Driver)
		pdb.Disconnect()
	}

	return NewDriver(pdb.Driver), cleanup
}

func cleanSectionTables(t *testing.T, db *sql.DB) {
	tables := []string{
		"section_apps",
		"sections",
		"app_images",
		"app_tags",
		"apps",
	}

	for _, table := range tables {
		_, err := db.Exec("DELETE FROM " + table)
		if err != nil {
			t.Logf("Warning: cannot clean table %s: %v", table, err)
		}
	}
}

func createTestSection(t *testing.T, repo *Driver, id, header, category string) {
	query := `
		INSERT INTO sections (id, header, category, created_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := repo.driver.ExecContext(
		context.Background(),
		query, id, header, category, time.Now().UnixNano(),
	)
	require.NoError(t, err)
}

func createTestSectionApp(t *testing.T, repo *Driver, sectionID, appID string, position int) {
	query := `
		INSERT INTO section_apps (section_id, app_id, position, created_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := repo.driver.ExecContext(
		context.Background(),
		query, sectionID, appID, position, time.Now().UnixNano(),
	)
	require.NoError(t, err)
}
