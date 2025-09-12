package application

import (
	"github.com/QMEOWQ/urlShortener/config"
	"github.com/QMEOWQ/urlShortener/internal/mw"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func NewEcho(cfg config.ServerConfig, validator echo.Validator) *echo.Echo {
	e := echo.New()

	// basic configuration
	e.HideBanner = true
	e.HidePort = true
	e.Server.WriteTimeout = cfg.WriteTimeout
	e.Server.ReadTimeout = cfg.ReadTimeout

	e.Validator = validator

	e.Use(mw.Logger)
	e.Use(middleware.Recover()) // recover from panics
	e.Use(middleware.CORS())    // handle CORS(跨域请求)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	return e
}
