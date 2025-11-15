package net

import (
	"breezystore/internal/views"
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/autumnterror/breezynotes/pkg/log"
	"github.com/labstack/echo/v4"
)

// GetPopularApps godoc
// @Summary Get popular apps
// @Description Возвращает список самых популярных приложений, отсортированных по рейтингу по убыванию.
// @Tags catalog
// @Accept json
// @Produce json
// @Param limit query int false "Max number of apps to return (default 20)"
// @Success 200 {array} views.App
// @Failure 500 {object} views.SWGError
// @Router /api/catalog/popular [get]
func (e *Echo) GetPopularApps(c echo.Context) error {
	const op = "net.GetPopularApps"
	log.Info(op, "")

	limit := parseLimit(c.QueryParam("limit"), 20)

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetPopularApps(ctx, limit)
	if err != nil {
		log.Error(op, "get popular apps", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, apps)
}

// GetNewApps godoc
// @Summary Get new apps
// @Description Возвращает список новых приложений, отсортированных по дате добавления по убыванию.
// @Tags catalog
// @Accept json
// @Produce json
// @Param limit query int false "Max number of apps to return (default 20)"
// @Success 200 {array} views.App
// @Failure 500 {object} views.SWGError
// @Router /api/catalog/new [get]
func (e *Echo) GetNewApps(c echo.Context) error {
	const op = "net.GetNewApps"
	log.Info(op, "")

	limit := parseLimit(c.QueryParam("limit"), 20)

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetNewApps(ctx, limit)
	if err != nil {
		log.Error(op, "get new apps", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, apps)
}

// GetPersonalizedCatalog godoc
// @Summary Get personalized catalog
// @Description Возвращает персонализированный список приложений на основе переданного embedding пользователя.
// @Tags catalog
// @Accept json
// @Produce json
// @Param limit query int false "Max number of apps to return (default 20)"
// @Param embedding body views.UserEmbedding true "User embedding"
// @Success 200 {array} views.App
// @Failure 400 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/catalog/personalized [post]
func (e *Echo) GetPersonalizedCatalog(c echo.Context) error {
	const op = "net.GetPersonalizedCatalog"
	log.Info(op, "")

	limit := parseLimit(c.QueryParam("limit"), 20)

	var emb views.UserEmbedding
	if err := c.Bind(&emb); err != nil {
		log.Error(op, "bind json", err)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "bad JSON"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetPersonalizedCatalog(ctx, emb, limit)
	if err != nil {
		log.Error(op, "get personalized catalog", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, apps)
}

// GetHomePage godoc
// @Summary Get homepage sections
// @Description Возвращает секции главной страницы с приложениями. Внутри секций приложения могут быть отсортированы по embedding пользователя.
// @Tags catalog
// @Accept json
// @Produce json
// @Param body body views.HomePageRequest true "Homepage request"
// @Success 200 {array} views.Section
// @Failure 400 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/catalog/homepage [post]
func (e *Echo) GetHomePage(c echo.Context) error {
	const op = "net.GetHomePage"
	log.Info(op, "")

	var req views.HomePageRequest
	if err := c.Bind(&req); err != nil {
		log.Error(op, "bind json", err)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "bad JSON"})
	}

	if req.LimitPerSection <= 0 {
		req.LimitPerSection = 10
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	sections, err := e.API.GetHomePage(ctx, req)
	if err != nil {
		log.Error(op, "get homepage", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, sections)
}

// GetFilteredCatalog godoc
// @Summary Get filtered catalog
// @Description Возвращает отфильтрованный и отсортированный список приложений на основе фильтров и embedding пользователя.
// @Tags catalog
// @Accept json
// @Produce json
// @Param body body views.FilteredCatalogRequest true "Filtered catalog request"
// @Success 200 {array} views.App
// @Failure 400 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/catalog/filtered [post]
func (e *Echo) GetFilteredCatalog(c echo.Context) error {
	const op = "net.GetFilteredCatalog"
	log.Info(op, "")

	var req views.FilteredCatalogRequest
	if err := c.Bind(&req); err != nil {
		log.Error(op, "bind json", err)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "bad JSON"})
	}

	if req.Limit <= 0 {
		req.Limit = 20
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetFilteredCatalog(ctx, req)
	if err != nil {
		log.Error(op, "get filtered catalog", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, apps)
}

// parseLimit — небольшой helper для чтения limit из query
func parseLimit(raw string, def int) int {
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
