package net

import (
	"breezystore/internal/config"
	"breezystore/internal/psql"
	"context"
	"errors"
	"fmt"
	"time"

	"net/http"

	"github.com/autumnterror/breezynotes/pkg/log"
	"github.com/autumnterror/breezynotes/pkg/utils/format"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

type Echo struct {
	echo *echo.Echo
	cfg  *config.Config
	API  psql.Repository
}

func New(
	cfg *config.Config,
	API psql.Repository,
) *Echo {
	e := &Echo{
		echo: echo.New(),
		cfg:  cfg,
		API:  API,
	}

	e.echo.GET("/swagger/*", echoSwagger.WrapHandler)
	e.echo.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))
	//e.echo.Use(middleware.Logger(), middleware.Recover())

	api := e.echo.Group("/api")
	{
		api.GET("/health", e.Healthz)
		user := api.Group("/user")
		{
			user.GET("", e.GetUser)
			user.GET("/embedding", e.GetUserEmbedding)
			user.POST("/embedding", e.UpdateUserEmbedding)
			user.GET("/favorites", e.GetUserFavorites)
			user.POST("/create", e.CreateUser)
			user.POST("/favorites/add", e.AddUserFavorite)
			user.DELETE("/favorites/remove", e.RemoveUserFavorite)
		}
		catalog := api.Group("/catalog")
		{
			catalog.GET("/popular", e.GetPopularApps)
			catalog.GET("/new", e.GetNewApps)
			catalog.POST("/personalized", e.GetPersonalizedCatalog)
			catalog.POST("/homepage", e.GetHomePage)
			catalog.POST("/filtered", e.GetFilteredCatalog)
		}
		app := api.Group("/app")
		{
			app.GET("", e.GetApp)
			app.GET("/by-category", e.GetAppsByCategory)
		}

		sections := api.Group("/sections")
		{
			sections.GET("", e.GetSections)
			sections.GET("/apps", e.GetSectionApps)
		}
	}

	return e
}

func (e *Echo) MustRun() {
	const op = "net.Run"

	if err := e.echo.Start(fmt.Sprintf(":%d", e.cfg.Port)); err != nil && !errors.Is(err, http.ErrServerClosed) {
		e.echo.Logger.Fatal(format.Error(op, err))
	}
}

func (e *Echo) Stop() error {
	const op = "net.Stop"

	if err := e.echo.Close(); err != nil {
		return format.Error(op, err)
	}
	return nil
}

// Healthz godoc
// @Summary Health check
// @Description Проверяет, что API живо и может отвечать
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/health [get]
func (e *Echo) Healthz(c echo.Context) error {
	const op = "net.Healthz"

	log.Info(op, "health check")

	// Простая проверка API + ping до базы
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	err := e.API.DBDryPing(ctx) // 👈 мы добавим это ниже
	if err != nil {
		log.Error(op, "database ping failed", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "fail",
		})
	}

	log.Success(op, "")
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
	})
}
