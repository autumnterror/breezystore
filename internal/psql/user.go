package psql

import (
	"breezystore/internal/views"
	"context"
	"time"
)

func (d *Driver) GetUserByID(ctx context.Context, userID string) (*views.User, error) {
	query := `SELECT id, name, created_at FROM users WHERE id = $1`

	var user views.User
	err := d.driver.QueryRowContext(ctx, query, userID).Scan(&user.ID, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Embedding получаем всегда
	embedding, _ := d.GetUserEmbedding(ctx, userID)
	if embedding != nil {
		user.Embedding = *embedding
	}

	return &user, nil
}

func (d *Driver) CreateUser(ctx context.Context, user *views.User) error {
	// Создаем пользователя
	userQuery := `INSERT INTO users (id, name, created_at) VALUES ($1, $2, $3)`
	_, err := d.driver.ExecContext(ctx, userQuery, user.ID, user.Name, time.Now().UTC().Unix())
	if err != nil {
		return err
	}

	// Создаем embedding если есть
	if len(user.Embedding.Values) > 0 {
		d.createUserEmbedding(ctx, user.ID, user.Embedding)
	}

	return nil
}

func (d *Driver) UpdateUserEmbedding(ctx context.Context, userID string, embedding views.UserEmbedding) error {
	// Удаляем старые
	deleteQuery := `DELETE FROM user_embeddings WHERE user_id = $1`
	d.driver.ExecContext(ctx, deleteQuery, userID)

	// Вставляем новые
	return d.createUserEmbedding(ctx, userID, embedding)
}

func (d *Driver) GetUserEmbedding(ctx context.Context, userID string) (*views.UserEmbedding, error) {
	query := `SELECT category, value FROM user_embeddings WHERE user_id = $1`

	rows, err := d.driver.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	embedding := views.UserEmbedding{Values: make(map[views.AppCategory]float64)}

	for rows.Next() {
		var category string
		var value float64
		if err := rows.Scan(&category, &value); err != nil {
			continue // Пропускаем ошибки в отдельных строках
		}
		embedding.Values[views.AppCategory(category)] = value
	}

	return &embedding, nil
}

func (d *Driver) createUserEmbedding(ctx context.Context, userID string, embedding views.UserEmbedding) error {
	query := `INSERT INTO user_embeddings (user_id, category, value) VALUES ($1, $2, $3)`

	for category, value := range embedding.Values {
		d.driver.ExecContext(ctx, query, userID, string(category), value)
		// Игнорируем ошибки вставки отдельных значений
	}

	return nil
}

func (d *Driver) UserExists(ctx context.Context, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`

	var exists bool
	err := d.driver.QueryRowContext(ctx, query, userID).Scan(&exists)
	return exists, err
}
