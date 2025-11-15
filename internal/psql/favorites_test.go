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

func TestFavoritesOperations(t *testing.T) {
	repo, cleanup := setupTestFavoritesDB(t)
	defer cleanup()

	ctx := context.Background()

	// Создаём пользователя
	_, err := repo.driver.ExecContext(ctx,
		`INSERT INTO users (id, name, created_at) VALUES ($1, $2, $3)`,
		"user-1", "Test User", time.Now().Unix(),
	)
	require.NoError(t, err)

	// Создаём тестовые приложения
	app1 := createTestAppWithEmbedding(t, repo, "fav-app-1", "game", 4.8, map[string]float64{})
	app2 := createTestAppWithEmbedding(t, repo, "fav-app-2", "music", 4.1, map[string]float64{})

	t.Run("add favorite", func(t *testing.T) {
		err := repo.AddFavorite(ctx, "user-1", app1.ID)
		assert.NoError(t, err)

		exists, err := repo.IsFavorite(ctx, "user-1", app1.ID)
		assert.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("add duplicate favorite", func(t *testing.T) {
		err := repo.AddFavorite(ctx, "user-1", app1.ID)
		assert.NoError(t, err) // должен игнорировать конфликт
	})

	t.Run("get favorites list", func(t *testing.T) {
		// добавим ещё одно приложение
		err := repo.AddFavorite(ctx, "user-1", app2.ID)
		assert.NoError(t, err)

		favs, err := repo.GetUserFavorites(ctx, "user-1")
		assert.NoError(t, err)

		require.Len(t, favs, 2)
		assert.Contains(t, []string{favs[0].ID, favs[1].ID}, "fav-app-1")
		assert.Contains(t, []string{favs[0].ID, favs[1].ID}, "fav-app-2")
	})

	t.Run("remove favorite", func(t *testing.T) {
		err := repo.RemoveFavorite(ctx, "user-1", app1.ID)
		assert.NoError(t, err)

		exists, err := repo.IsFavorite(ctx, "user-1", app1.ID)
		assert.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("favorites empty after deletion", func(t *testing.T) {
		// удаляем второе
		_ = repo.RemoveFavorite(ctx, "user-1", app2.ID)

		favs, err := repo.GetUserFavorites(ctx, "user-1")
		assert.NoError(t, err)
		assert.Len(t, favs, 0)
	})
}

//
// ---- SETUP FUNCTIONS ----
//

func setupTestFavoritesDB(t *testing.T) (*Driver, func()) {
	pdb := MustConnect(config.Test())

	cleanup := func() {
		cleanFavoritesTables(t, pdb.Driver)
		pdb.Disconnect()
	}

	return NewDriver(pdb.Driver), cleanup
}

func cleanFavoritesTables(t *testing.T, db *sql.DB) {
	tables := []string{
		"user_favorites",
		"app_images",
		"app_tags",
		"apps",
		"users",
	}

	for _, table := range tables {
		_, err := db.Exec("DELETE FROM " + table)
		if err != nil {
			t.Logf("Warning: cannot clean table %s: %v", table, err)
		}
	}
}
