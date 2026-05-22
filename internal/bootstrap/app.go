package bootstrap

import (
	"context"

	"radius/internal/config"
	"radius/internal/handler"
	"radius/internal/repository"
	"radius/internal/router"
	"radius/internal/service"
	"radius/pkg/database"
	"radius/pkg/jwtx"
	"radius/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type App struct {
	Engine *gin.Engine
	DB     *gorm.DB
	SQLXDB *sqlx.DB
	Redis  *redis.Client
	Logger *logger.Logger
}

func NewApp(cfg *config.Config) (*App, error) {
	log, err := logger.New(cfg.Log)
	if err != nil {
		return nil, err
	}
	db, err := database.NewMySQL(cfg.MySQL)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlxDB := sqlx.NewDb(sqlDB, "mysql")
	rdb, err := database.NewRedis(context.Background(), cfg.Redis)
	if err != nil {
		return nil, err
	}
	if cfg.App.Env == "local" || cfg.App.Env == "dev" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()
	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	jwtManager := jwtx.NewManager(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.AccessExpiresIn, cfg.JWT.RefreshExpiresIn)
	authSvc := service.NewAuthService(userRepo, jwtManager)
	postSvc := service.NewPostService(postRepo)
	authHandler := handler.NewAuthHandler(authSvc)
	postHandler := handler.NewPostHandler(postSvc)
	router.Register(engine, router.Dependencies{Logger: log, JWTManager: jwtManager, AuthHandler: authHandler, PostHandler: postHandler})
	return &App{Engine: engine, DB: db, SQLXDB: sqlxDB, Redis: rdb, Logger: log}, nil
}

func (a *App) Close() {
	if a.Redis != nil {
		_ = a.Redis.Close()
	}
	if a.SQLXDB != nil {
		_ = a.SQLXDB.Close()
	}
	if a.Logger != nil {
		_ = a.Logger.Sync()
	}
}
