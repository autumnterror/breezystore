package psql

import (
	"breezystore/internal/views"
	"context"
)

// GetSections — возвращает список секций без приложений
func (d *Driver) GetSections(ctx context.Context) ([]views.Section, error) {
	query := `
        SELECT id, header, category
        FROM sections
        ORDER BY created_at ASC
    `

	rows, err := d.driver.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sections []views.Section

	for rows.Next() {
		var s views.Section
		if err := rows.Scan(&s.ID, &s.Header, &s.Category); err != nil {
			continue
		}
		sections = append(sections, s)
	}

	return sections, nil
}

// GetSectionApps — возвращает приложения для секции
func (d *Driver) GetSectionApps(ctx context.Context, sectionID string, limit int) ([]views.App, error) {
	query := `
        SELECT app_id
        FROM section_apps
        WHERE section_id = $1
        ORDER BY position ASC, id ASC
        LIMIT $2
    `

	rows, err := d.driver.QueryContext(ctx, query, sectionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		appIDs = append(appIDs, id)
	}

	// Если нет приложений — возвращаем пустой список
	if len(appIDs) == 0 {
		return []views.App{}, nil
	}

	// Берём приложения пачкой из нашего apps repo
	return d.GetAppsByIDs(ctx, appIDs)
}
