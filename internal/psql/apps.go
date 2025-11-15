package psql

import (
	"breezystore/internal/views"
	"context"
	"database/sql"
	"encoding/json"

	"github.com/lib/pq"
)

// ------------------ UTILS ------------------

func readEmbedding(data []byte) map[views.AppCategory]float64 {
	if len(data) == 0 {
		return map[views.AppCategory]float64{}
	}

	raw := make(map[string]float64)
	_ = json.Unmarshal(data, &raw)

	res := make(map[views.AppCategory]float64)
	for k, v := range raw {
		res[views.AppCategory(k)] = v
	}

	return res
}

// ------------------ MAIN METHODS ------------------

func (d *Driver) GetAppByID(ctx context.Context, appID string) (*views.App, error) {
	query := `
        SELECT id, name, description, icon_small, icon_large, category, developer_name,
               age_rating, apk_url, rating, embedding
        FROM apps WHERE id = $1
    `

	var app views.App
	var iconSmall, iconLarge string
	var embeddingJSON []byte

	err := d.driver.QueryRowContext(ctx, query, appID).Scan(
		&app.ID,
		&app.Name,
		&app.Description,
		&iconSmall,
		&iconLarge,
		&app.Category,
		&app.DeveloperName,
		&app.AgeRating,
		&app.APKURL,
		&app.Rating,
		&embeddingJSON,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// Icon
	if iconSmall != "" || iconLarge != "" {
		app.IconURL = &views.AppIcon{
			Small: iconSmall,
			Large: iconLarge,
		}
	}

	// Embedding
	app.Embedding = readEmbedding(embeddingJSON)

	// Images
	if images, err := d.GetAppImages(ctx, appID); err == nil {
		app.Images = images
	}

	// Tags
	if tags, err := d.GetAppTags(ctx, appID); err == nil {
		app.Tags = tags
	}

	return &app, nil
}

func (d *Driver) GetAppsByIDs(ctx context.Context, ids []string) ([]views.App, error) {
	if len(ids) == 0 {
		return []views.App{}, nil
	}

	query := `
        SELECT id, name, description, icon_small, icon_large, category,
               developer_name, age_rating, apk_url, rating, embedding
        FROM apps
        WHERE id = ANY($1::text[])
    `

	rows, err := d.driver.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []views.App

	for rows.Next() {
		var app views.App
		var iconSmall, iconLarge string
		var embeddingJSON []byte

		if err := rows.Scan(
			&app.ID, &app.Name, &app.Description,
			&iconSmall, &iconLarge,
			&app.Category, &app.DeveloperName,
			&app.AgeRating, &app.APKURL, &app.Rating,
			&embeddingJSON,
		); err != nil {
			continue
		}

		if iconSmall != "" || iconLarge != "" {
			app.IconURL = &views.AppIcon{
				Small: iconSmall,
				Large: iconLarge,
			}
		}

		app.Embedding = readEmbedding(embeddingJSON)

		apps = append(apps, app)
	}

	return apps, nil
}

func (d *Driver) GetAppsByCategory(ctx context.Context, category views.AppCategory, limit int) ([]views.App, error) {
	query := `
        SELECT id, name, description, icon_small, icon_large, category,
               developer_name, age_rating, apk_url, rating, embedding
        FROM apps
        WHERE category = $1
        ORDER BY rating DESC, created_at DESC
        LIMIT $2
    `

	rows, err := d.driver.QueryContext(ctx, query, string(category), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []views.App

	for rows.Next() {
		var app views.App
		var iconSmall, iconLarge string
		var embeddingJSON []byte

		err := rows.Scan(
			&app.ID, &app.Name, &app.Description,
			&iconSmall, &iconLarge,
			&app.Category, &app.DeveloperName,
			&app.AgeRating, &app.APKURL, &app.Rating,
			&embeddingJSON,
		)
		if err != nil {
			continue
		}

		if iconSmall != "" || iconLarge != "" {
			app.IconURL = &views.AppIcon{
				Small: iconSmall,
				Large: iconLarge,
			}
		}

		app.Embedding = readEmbedding(embeddingJSON)

		apps = append(apps, app)
	}

	return apps, nil
}

func (d *Driver) GetNewApps(ctx context.Context, limit int) ([]views.App, error) {
	query := `
        SELECT id, name, description, icon_small, icon_large, category,
               developer_name, age_rating, apk_url, rating, embedding
        FROM apps
        ORDER BY created_at DESC, id ASC
        LIMIT $1
    `

	rows, err := d.driver.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []views.App

	for rows.Next() {
		var app views.App
		var iconSmall, iconLarge string
		var embeddingJSON []byte

		if err := rows.Scan(
			&app.ID, &app.Name, &app.Description,
			&iconSmall, &iconLarge,
			&app.Category, &app.DeveloperName,
			&app.AgeRating,
			&app.APKURL, &app.Rating,
			&embeddingJSON,
		); err != nil {
			continue
		}

		app.IconURL = &views.AppIcon{Small: iconSmall, Large: iconLarge}
		app.Embedding = readEmbedding(embeddingJSON)

		apps = append(apps, app)
	}

	return apps, nil
}

func (d *Driver) GetPopularApps(ctx context.Context, limit int) ([]views.App, error) {
	query := `
        SELECT id, name, description, icon_small, icon_large, category,
               developer_name, age_rating, apk_url, rating, embedding
        FROM apps  
        ORDER BY rating DESC
        LIMIT $1
    `

	rows, err := d.driver.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []views.App
	for rows.Next() {
		var app views.App
		var iconSmall, iconLarge string
		var embeddingJSON []byte

		if err := rows.Scan(
			&app.ID, &app.Name, &app.Description,
			&iconSmall, &iconLarge,
			&app.Category,
			&app.DeveloperName, &app.AgeRating,
			&app.APKURL, &app.Rating,
			&embeddingJSON,
		); err != nil {
			continue
		}

		app.IconURL = &views.AppIcon{Small: iconSmall, Large: iconLarge}
		app.Embedding = readEmbedding(embeddingJSON)

		apps = append(apps, app)
	}
	return apps, nil
}

// ------------------ Gallery + Tags remain unchanged ------------------

func (d *Driver) GetAppImages(ctx context.Context, appID string) ([]views.AppImage, error) {
	query := `
        SELECT id, url, description
        FROM app_images
        WHERE app_id = $1
        ORDER BY created_at ASC
    `

	rows, err := d.driver.QueryContext(ctx, query, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []views.AppImage
	for rows.Next() {
		var img views.AppImage
		if err := rows.Scan(&img.ID, &img.URL, &img.Description); err != nil {
			continue
		}
		images = append(images, img)
	}
	return images, nil
}

func (d *Driver) GetAppTags(ctx context.Context, appID string) ([]views.AppTag, error) {
	query := `SELECT tag FROM app_tags WHERE app_id = $1`

	rows, err := d.driver.QueryContext(ctx, query, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []views.AppTag
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			continue
		}
		tags = append(tags, views.AppTag(tag))
	}

	return tags, nil
}
