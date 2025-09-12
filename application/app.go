package application

import (
	"context"
	"database/sql"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QMEOWQ/urlShortener/config"
	"github.com/QMEOWQ/urlShortener/database"
	"github.com/QMEOWQ/urlShortener/internal/api"
	"github.com/QMEOWQ/urlShortener/internal/cache"
	"github.com/QMEOWQ/urlShortener/internal/service"
	"github.com/QMEOWQ/urlShortener/pkg/emailsender"
	"github.com/QMEOWQ/urlShortener/pkg/hasher"
	"github.com/QMEOWQ/urlShortener/pkg/jwt"
	"github.com/QMEOWQ/urlShortener/pkg/logger"
	"github.com/QMEOWQ/urlShortener/pkg/randnum"
	"github.com/QMEOWQ/urlShortener/pkg/shortcode"
	"github.com/QMEOWQ/urlShortener/pkg/validator"
	"github.com/labstack/echo/v4"
)

type Application struct {
	e           *echo.Echo
	db          *sql.DB
	redisClient *cache.RedisCache
	urlService  *service.URLService
	urlHandler  *api.URLHandler
	userHandler *api.UserHandler
	cfg         *config.Config
	// shortCodeGenerator *shortcode.ShortCode
	jwt *jwt.JWT
}

func InitApp(filePath string) (*Application, error) {
	// Load config
	cfg, err := config.NewConfig(filePath)
	if err != nil {
		return nil, err
	}

	// init logger
	logger.InitLogger(cfg.Logger)

	// init db
	db, err := database.NewDB(cfg.Database)
	if err != nil {
		return nil, err
	}

	// init redis
	redisClient, err := cache.NewRedisCache(cfg.Redis)
	if err != nil {
		return nil, err
	}

	// init pkg
	emailSender, err := emailsender.NewEmailSender(cfg.Email)
	if err != nil {
		return nil, err
	}

	passwordHash := hasher.NewPasswordHash()

	jwt := jwt.NewJWT(cfg.JWT)

	randNum := randnum.NewRandNum(cfg.RandNum)

	shortCode := shortcode.NewShortCode(cfg.ShortCode)

	customValidator := validator.NewCustomValidator()

	// init service
	urlService := service.NewURLService(db, shortCode, redisClient, cfg.App)
	userService := service.NewUserService(db, passwordHash, jwt, redisClient, emailSender, randNum)

	// init handler
	urlHandler := api.NewURLHandler(urlService)
	userHandler := api.NewUserHandler(userService)

	// init echo
	e := NewEcho(cfg.Server, customValidator)

	a := &Application{
		e:           e,
		db:          db,
		redisClient: redisClient,
		urlService:  urlService,
		urlHandler:  urlHandler,
		userHandler: userHandler,
		cfg:         cfg,
		jwt:         jwt,
	}

	a.initRouter()
	return a, nil

	// e.Server.WriteTimeout = cfg.Server.WriteTimeout
	// e.Server.ReadTimeout = cfg.Server.ReadTimeout
	// e.Use(middleware.Logger())
	// e.Use(middleware.Recover())
	// e.Use(middleware.CORS())

	// e.POST("/api/url", a.urlHandler.CreateURL)
	// e.GET("/:code", a.urlHandler.RedirectURL)
	// e.Validator = validator.NewCustomValidator()
	// a.e = e
}

func (a *Application) Start() {
	go a.syncViews2DB()

	go func() {
		if err := a.e.Start(a.cfg.Server.Addr); err != nil {
			logger.Fatal(err.Error())
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	a.shutdown()
}

func (a *Application) syncViews2DB() {
	ticker := time.NewTicker(a.cfg.App.SyncViewDuration)
	defer ticker.Stop()

	for range ticker.C {
		func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()

			if err := a.urlService.SyncViews2DB(ctx); err != nil {
				logger.Error(err.Error())
			}
		}()
	}
}

// gracefully shutdown the server
func (a *Application) shutdown() {
	defer func() {
		if err := a.db.Close(); err != nil {
			logger.Error(err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := a.e.Shutdown(ctx); err != nil {
		logger.Error(err.Error())
	}
}
