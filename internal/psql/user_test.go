package psql

import (
	"breezystore/internal/config"
	"breezystore/internal/views"
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsersOperations(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	userID := "test-user-123"
	user := &views.User{
		ID:   userID,
		Name: "Test User",
		Embedding: views.UserEmbedding{
			Values: map[views.AppCategory]float64{
				views.CategoryGame:  0.7,
				views.CategoryMusic: 0.2,
			},
		},
		CreatedAt: time.Now().Unix(),
	}

	t.Run("create and get user", func(t *testing.T) {
		// Создаем пользователя
		err := repo.CreateUser(context.Background(), user)
		assert.NoError(t, err)

		// Проверяем что создался
		exists, err := repo.UserExists(context.Background(), userID)
		assert.NoError(t, err)
		assert.True(t, exists)

		// Получаем пользователя
		fetchedUser, err := repo.GetUserByID(context.Background(), userID)
		assert.NoError(t, err)
		require.NotNil(t, fetchedUser)

		assert.Equal(t, user.ID, fetchedUser.ID)
		assert.Equal(t, user.Name, fetchedUser.Name)
	})

	t.Run("user embedding operations", func(t *testing.T) {
		// Получаем embedding
		embedding, err := repo.GetUserEmbedding(context.Background(), userID)
		assert.NoError(t, err)
		assert.Len(t, embedding.Values, 2)
		assert.Equal(t, 0.7, embedding.Values[views.CategoryGame])

		// Обновляем embedding
		newEmbedding := views.UserEmbedding{
			Values: map[views.AppCategory]float64{
				views.CategoryEducation: 0.9,
				views.CategoryHealth:    0.1,
			},
		}

		err = repo.UpdateUserEmbedding(context.Background(), userID, newEmbedding)
		assert.NoError(t, err)

		// Проверяем обновление
		updatedEmbedding, err := repo.GetUserEmbedding(context.Background(), userID)
		assert.NoError(t, err)
		assert.Len(t, updatedEmbedding.Values, 2)
		assert.Equal(t, 0.9, updatedEmbedding.Values[views.CategoryEducation])
	})

	t.Run("user exists check", func(t *testing.T) {
		// Существующий пользователь
		exists, err := repo.UserExists(context.Background(), userID)
		assert.NoError(t, err)
		assert.True(t, exists)

		// Несуществующий пользователь
		exists, err = repo.UserExists(context.Background(), "non-existent-user")
		assert.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("create user without embedding", func(t *testing.T) {
		user2 := &views.User{
			ID:        "user-no-embedding",
			Name:      "User Without Embedding",
			CreatedAt: time.Now().Unix(),
			Embedding: views.UserEmbedding{Values: map[views.AppCategory]float64{}}, // Пустой embedding
		}

		err := repo.CreateUser(context.Background(), user2)
		assert.NoError(t, err)

		// Проверяем что можно получить
		fetched, err := repo.GetUserByID(context.Background(), "user-no-embedding")
		assert.NoError(t, err)
		assert.Equal(t, "User Without Embedding", fetched.Name)
	})
}

func TestEdgeCases(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	t.Run("get non-existent user", func(t *testing.T) {
		user, err := repo.GetUserByID(context.Background(), "ghost-user")
		assert.Error(t, err)
		assert.Nil(t, user)
	})

	t.Run("update embedding for non-existent user", func(t *testing.T) {
		embedding := views.UserEmbedding{
			Values: map[views.AppCategory]float64{views.CategoryGame: 1.0},
		}

		err := repo.UpdateUserEmbedding(context.Background(), "ghost-user", embedding)
		assert.NoError(t, err) // В упрощенной версии ошибки может и не быть
	})

	t.Run("empty embedding", func(t *testing.T) {
		emptyEmbedding := views.UserEmbedding{Values: map[views.AppCategory]float64{}}

		err := repo.UpdateUserEmbedding(context.Background(), "some-user", emptyEmbedding)
		assert.NoError(t, err) // Должно работать без ошибок
	})
}

// Упрощенная настройка тестовой БД
func setupTestDB(t *testing.T) (*Driver, func()) {
	pdb := MustConnect(config.Test())

	// Функция очистки
	cleanup := func() {
		cleanTables(t, pdb.Driver)
		pdb.Disconnect()
	}

	return NewDriver(pdb.Driver), cleanup
}

// Очистка таблиц
func cleanTables(t *testing.T, db *sql.DB) {
	tables := []string{"user_embeddings", "users"}

	for _, table := range tables {
		_, err := db.Exec("DELETE FROM " + table)
		if err != nil {
			t.Logf("Warning: could not clean table %s: %v", table, err)
		}
	}
}
