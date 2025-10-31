package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"ichiyoshi.co.jp/api/internal/handler"
)

func SetupRouter(userhandler *handler.UserHandler) (*echo.Echo, error) {
	e := echo.New()
	e.Use(middleware.Logger())
	e.GET("/user/:id", userhandler.GetUser)
	return e, nil
}