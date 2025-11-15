package net

import (
	"breezystore/internal/psql"
	"breezystore/internal/views"
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/autumnterror/breezynotes/pkg/log"
	"github.com/labstack/echo/v4"
)

// ---------- APPS ----------

// GetApp godoc
// @Summary Get app by ID
// @Description Возвращает приложение по appId.
// @Tags app
// @Accept json
// @Produce json
// @Param appId query string true "App ID"
// @Success 200 {object} views.App
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/app [get]
func (e *Echo) GetApp(c echo.Context) error {
	const op = "net.GetApp"
	log.Info(op, "")

	appID := c.QueryParam("appId")
	if appID == "" {
		log.Warn(op, "empty appId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "appId is required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	app, err := e.API.GetAppByID(ctx, appID)
	if err != nil {
		if errors.Is(err, psql.ErrNotFound) {
			log.Warn(op, "app not found", err)
			return c.JSON(http.StatusNotFound, views.SWGError{Error: "app not found"})
		}
		log.Error(op, "get app by id", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")
	return c.JSON(http.StatusOK, app)
}

// GetAppsByCategory godoc
// @Summary Get apps by category
// @Description Возвращает список приложений по категории, отсортированных по рейтингу по убыванию.
// @Tags app
// @Accept json
// @Produce json
// @Param category query string true "App category (game, music, productivity, social, education, health, finance)"
// @Param limit query int false "Max number of apps to return (default 20)"
// @Success 200 {array} views.App
// @Failure 400 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/app/by-category [get]
func (e *Echo) GetAppsByCategory(c echo.Context) error {
	const op = "net.GetAppsByCategory"
	log.Info(op, "")

	categoryStr := c.QueryParam("category")
	if categoryStr == "" {
		log.Warn(op, "empty category", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "category is required"})
	}

	limit := parseLimitApp(c.QueryParam("limit"), 20)

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetAppsByCategory(ctx, views.AppCategory(categoryStr), limit)
	if err != nil {
		log.Error(op, "get apps by category", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")
	return c.JSON(http.StatusOK, apps)
}

// ---------- SECTIONS ----------

// GetSections godoc
// @Summary Get sections list
// @Description Возвращает список секций (без приложений).
// @Tags section
// @Accept json
// @Produce json
// @Success 200 {array} views.Section
// @Failure 500 {object} views.SWGError
// @Router /api/sections [get]
func (e *Echo) GetSections(c echo.Context) error {
	const op = "net.GetSections"
	log.Info(op, "")

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	sections, err := e.API.GetSections(ctx)
	if err != nil {
		log.Error(op, "get sections", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")
	return c.JSON(http.StatusOK, sections)
}

// GetSectionApps godoc
// @Summary Get apps in section
// @Description Возвращает список приложений внутри секции.
// @Tags section
// @Accept json
// @Produce json
// @Param sectionId query string true "Section ID"
// @Param limit query int false "Max number of apps to return (default 20)"
// @Success 200 {array} views.App
// @Failure 400 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/sections/apps [get]
func (e *Echo) GetSectionApps(c echo.Context) error {
	const op = "net.GetSectionApps"
	log.Info(op, "")

	sectionID := c.QueryParam("sectionId")
	if sectionID == "" {
		log.Warn(op, "empty sectionId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "sectionId is required"})
	}

	limit := parseLimitApp(c.QueryParam("limit"), 20)

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	apps, err := e.API.GetSectionApps(ctx, sectionID, limit)
	if err != nil {
		log.Error(op, "get section apps", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")
	return c.JSON(http.StatusOK, apps)
}

// маленький локальный helper, чтобы не трогать catalog_handlers.go
func parseLimitApp(raw string, def int) int {
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
