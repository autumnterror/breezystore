package net

import (
	"breezystore/internal/psql"
	"breezystore/internal/views"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/autumnterror/breezynotes/pkg/log"
	"github.com/autumnterror/breezynotes/pkg/utils/id"
	"github.com/labstack/echo/v4"
)

// GetUser godoc
// @Summary Get user by ID
// @Description Возвращает пользователя по userId. Если пользователь не найден — 404.
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Success 200 {object} views.User
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user [get]
func (e *Echo) GetUser(c echo.Context) error {
	const op = "net.GetUser"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	if userID == "" {
		log.Warn(op, "empty userId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId is required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	user, err := e.API.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, psql.ErrNotFound) {
			log.Warn(op, "user not found", err)
			return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
		}
		log.Error(op, "get user by id", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, user)
}

// GetUserEmbedding godoc
// @Summary Get user embedding
// @Description Возвращает вектор предпочтений пользователя (embedding).
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Success 200 {object} views.UserEmbedding
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/embedding [get]
func (e *Echo) GetUserEmbedding(c echo.Context) error {
	const op = "net.GetUserEmbedding"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	if userID == "" {
		log.Warn(op, "empty userId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId is required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	exists, err := e.API.UserExists(ctx, userID)
	if err != nil {
		log.Error(op, "check user exists", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if !exists {
		log.Warn(op, "user not found", nil)
		return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
	}

	embedding, err := e.API.GetUserEmbedding(ctx, userID)
	if err != nil {
		log.Error(op, "get user embedding", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if embedding == nil {
		embedding = &views.UserEmbedding{Values: map[views.AppCategory]float64{}}
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, embedding)
}

// UpdateUserEmbedding godoc
// @Summary Update user embedding
// @Description Обновляет вектор предпочтений пользователя. Перезаписывает весь embedding.
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Param embedding body views.UserEmbedding true "User embedding payload"
// @Success 204 "no content"
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/embedding [post]
func (e *Echo) UpdateUserEmbedding(c echo.Context) error {
	const op = "net.UpdateUserEmbedding"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	if userID == "" {
		log.Warn(op, "empty userId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId is required"})
	}

	var req views.UserEmbedding
	if err := c.Bind(&req); err != nil {
		log.Error(op, "bind json", err)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "bad JSON"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	exists, err := e.API.UserExists(ctx, userID)
	if err != nil {
		log.Error(op, "check user exists", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if !exists {
		log.Warn(op, "user not found", nil)
		return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
	}

	if err := e.API.UpdateUserEmbedding(ctx, userID, req); err != nil {
		log.Error(op, "update user embedding", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.NoContent(http.StatusNoContent)
}

// GetUserFavorites godoc
// @Summary Get user favorite apps
// @Description Возвращает список избранных приложений пользователя.
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Success 200 {array} views.App
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/favorites [get]
func (e *Echo) GetUserFavorites(c echo.Context) error {
	const op = "net.GetUserFavorites"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	if userID == "" {
		log.Warn(op, "empty userId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId is required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	exists, err := e.API.UserExists(ctx, userID)
	if err != nil {
		log.Error(op, "check user exists", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if !exists {
		log.Warn(op, "user not found", nil)
		return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
	}

	apps, err := e.API.GetUserFavorites(ctx, userID)
	if err != nil {
		log.Error(op, "get user favorites", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusOK, apps)
}

// CreateUser godoc
// @Summary Create new user
// @Description Создаёт нового пользователя. Задает новый айди
// @Tags user
// @Accept json
// @Produce json
// @Param user body views.User true "User info"
// @Success 201 {object} views.User
// @Failure 400 {object} views.SWGError
// @Failure 409 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/create [post]
func (e *Echo) CreateUser(c echo.Context) error {
	const op = "net.CreateUser"
	log.Info(op, "")

	var req views.User
	if err := c.Bind(&req); err != nil {
		log.Error(op, "bind json", err)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "bad JSON"})
	}

	if req.Name == "" {
		log.Warn(op, "missing fields", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "id and name are required"})
	}
	req.ID = id.New()
	req.CreatedAt = time.Now().UTC().Unix()
	req.UpdatedAt = time.Now().UTC().Unix()

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	// Создаём пользователя
	if err := e.API.CreateUser(ctx, &req); err != nil {
		log.Error(op, "create user", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "cannot create user"})
	}

	log.Success(op, "")

	return c.JSON(http.StatusCreated, req)
}

// AddUserFavorite godoc
// @Summary Add app to user favorites
// @Description Добавляет приложение в избранное пользователя.
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Param appId query string true "App ID"
// @Success 204 "no content"
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/favorites/add [post]
func (e *Echo) AddUserFavorite(c echo.Context) error {
	const op = "net.AddUserFavorite"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	appID := c.QueryParam("appId")

	if userID == "" || appID == "" {
		log.Warn(op, "missing userId or appId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId and appId are required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	// Проверяем что пользователь существует
	exists, err := e.API.UserExists(ctx, userID)
	if err != nil {
		log.Error(op, "check user exists", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if !exists {
		log.Warn(op, "user not found", nil)
		return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
	}

	// Проверяем что приложение существует
	if _, err := e.API.GetAppByID(ctx, appID); err != nil {
		if errors.Is(err, psql.ErrNotFound) {
			log.Warn(op, "app not found", err)
			return c.JSON(http.StatusNotFound, views.SWGError{Error: "app not found"})
		}
		log.Error(op, "get app by id", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	// Добавляем в избранное
	if err := e.API.AddFavorite(ctx, userID, appID); err != nil {
		log.Error(op, "add favorite", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.NoContent(http.StatusNoContent)
}

// RemoveUserFavorite godoc
// @Summary Remove app from user favorites
// @Description Удаляет приложение из избранного пользователя.
// @Tags user
// @Accept json
// @Produce json
// @Param userId query string true "User ID"
// @Param appId query string true "App ID"
// @Success 204 "no content"
// @Failure 400 {object} views.SWGError
// @Failure 404 {object} views.SWGError
// @Failure 500 {object} views.SWGError
// @Router /api/user/favorites/remove [delete]
func (e *Echo) RemoveUserFavorite(c echo.Context) error {
	const op = "net.RemoveUserFavorite"
	log.Info(op, "")

	userID := c.QueryParam("userId")
	appID := c.QueryParam("appId")

	if userID == "" || appID == "" {
		log.Warn(op, "missing userId or appId", nil)
		return c.JSON(http.StatusBadRequest, views.SWGError{Error: "userId and appId are required"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	// Проверяем что пользователь существует
	exists, err := e.API.UserExists(ctx, userID)
	if err != nil {
		log.Error(op, "check user exists", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}
	if !exists {
		log.Warn(op, "user not found", nil)
		return c.JSON(http.StatusNotFound, views.SWGError{Error: "user not found"})
	}

	// Проверять существование app тут не обязательно — удаление идемпотентное,
	// но можно оставить всё как есть.
	if err := e.API.RemoveFavorite(ctx, userID, appID); err != nil {
		log.Error(op, "remove favorite", err)
		return c.JSON(http.StatusInternalServerError, views.SWGError{Error: "internal error"})
	}

	log.Success(op, "")

	return c.NoContent(http.StatusNoContent)
}
