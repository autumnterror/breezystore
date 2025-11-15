package psql

import (
	"breezystore/internal/views"
	"context"
	"time"
)

// AddFavorite — добавить приложение в избранное
func (d *Driver) AddFavorite(ctx context.Context, userID, appID string) error {
	query := `
        INSERT INTO user_favorites (user_id, app_id, created_at)
        VALUES ($1, $2, $3)
        ON CONFLICT (user_id, app_id) DO NOTHING
    `
	_, err := d.driver.ExecContext(ctx, query, userID, appID, time.Now().Unix())
	return err
}

// RemoveFavorite — удалить приложение из избранного
func (d *Driver) RemoveFavorite(ctx context.Context, userID, appID string) error {
	query := `DELETE FROM user_favorites WHERE user_id = $1 AND app_id = $2`
	_, err := d.driver.ExecContext(ctx, query, userID, appID)
	return err
}

// IsFavorite — проверка, что приложение в избранном
func (d *Driver) IsFavorite(ctx context.Context, userID, appID string) (bool, error) {
	query := `
        SELECT EXISTS(
            SELECT 1 FROM user_favorites WHERE user_id = $1 AND app_id = $2
        )
    `
	var exists bool
	err := d.driver.QueryRowContext(ctx, query, userID, appID).Scan(&exists)
	return exists, err
}

// GetUserFavorites — получить список App, добавленных в избранное
func (d *Driver) GetUserFavorites(ctx context.Context, userID string) ([]views.App, error) {
	query := `
        SELECT app_id
        FROM user_favorites
        WHERE user_id = $1
        ORDER BY created_at DESC
    `

	rows, err := d.driver.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var appID string
		if err := rows.Scan(&appID); err != nil {
			continue
		}
		ids = append(ids, appID)
	}

	if len(ids) == 0 {
		return []views.App{}, nil
	}

	return d.GetAppsByIDs(ctx, ids)
}
