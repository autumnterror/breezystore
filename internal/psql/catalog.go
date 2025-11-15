package psql

import (
	"breezystore/internal/views"
	"context"
	"sort"
)

// ---------- Утилита: подсчёт score ----------

func calcScore(app views.App, emb views.UserEmbedding) float64 {
	score := 0.0
	for cat, userValue := range emb.Values {
		appValue, ok := app.Embedding[cat]
		if ok {
			score += userValue * appValue
		}
	}
	return score
}

// ---------- Personalized Catalog ----------

func (d *Driver) GetPersonalizedCatalog(ctx context.Context, emb views.UserEmbedding, limit int) ([]views.App, error) {
	// Забираем популярные приложения (фильтр по рейтингу 0+)
	apps, err := d.GetPopularApps(ctx, 500)
	if err != nil {
		return nil, err
	}

	// Считаем score
	type scored struct {
		app   views.App
		score float64
	}

	list := make([]scored, 0, len(apps))
	for _, app := range apps {
		appScore := calcScore(app, emb)
		list = append(list, scored{app: app, score: appScore})
	}

	// Сортируем по score DESC
	sort.Slice(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})

	// Режем по лимиту
	res := make([]views.App, 0, limit)
	for i := 0; i < len(list) && i < limit; i++ {
		res = append(res, list[i].app)
	}

	return res, nil
}

// ---------- Homepage Sections ----------

func (d *Driver) GetHomePage(ctx context.Context, req views.HomePageRequest) ([]views.Section, error) {

	sections, err := d.GetSections(ctx)
	if err != nil {
		return nil, err
	}

	for i := range sections {
		apps, err := d.GetSectionApps(ctx, sections[i].ID, req.LimitPerSection)
		if err != nil {
			continue
		}

		// Персонализация внутри секции
		if req.UserEmbedding != nil {
			emb := *req.UserEmbedding
			sort.Slice(apps, func(a, b int) bool {
				return calcScore(apps[a], emb) > calcScore(apps[b], emb)
			})
		}

		sections[i].Apps = apps
	}

	return sections, nil
}

// ---------- Filtered Catalog ----------

func (d *Driver) GetFilteredCatalog(ctx context.Context, req views.FilteredCatalogRequest) ([]views.App, error) {

	// Шаг 1: берём базовый список по рейтингу
	apps, err := d.GetPopularApps(ctx, 500)
	if err != nil {
		return nil, err
	}

	// Шаг 2: применяем фильтры (без цен, т.к. их в схеме нет)
	filtered := make([]views.App, 0)
	for _, a := range apps {
		// category filter
		if len(req.Filters.Categories) > 0 {
			match := false
			for _, c := range req.Filters.Categories {
				if a.Category == c {
					match = true
				}
			}
			if !match {
				continue
			}
		}

		// rating filter
		if a.Rating < req.Filters.MinRating {
			continue
		}

		filtered = append(filtered, a)
	}

	// Шаг 3: сортируем по score
	sort.Slice(filtered, func(i, j int) bool {
		return calcScore(filtered[i], req.UserEmbedding) >
			calcScore(filtered[j], req.UserEmbedding)
	})

	// Шаг 4: лимит
	if len(filtered) > req.Limit {
		filtered = filtered[:req.Limit]
	}

	return filtered, nil
}
