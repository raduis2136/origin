package router

import (
	"net/http"

	"radius/internal/handler"
	"radius/internal/middleware"
	"radius/pkg/jwtx"
	"radius/pkg/logger"
	"radius/pkg/response"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Logger      *logger.Logger
	JWTManager  *jwtx.Manager
	AuthHandler *handler.AuthHandler
	PostHandler *handler.PostHandler
}

func Register(engine *gin.Engine, deps Dependencies) {
	engine.Use(middleware.RequestLogger(deps.Logger), middleware.Recovery(deps.Logger))

	engine.GET("/healthz", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", deps.AuthHandler.Register)
			auth.POST("/login", deps.AuthHandler.Login)
			auth.POST("/refresh", deps.AuthHandler.Refresh)
		}

		protected := api.Group("")
		protected.Use(middleware.JWTAuth(deps.JWTManager))
		{
			protected.GET("/profile", func(c *gin.Context) {
				response.Success(c, gin.H{"user_id": c.GetUint("user_id")})
			})

			posts := protected.Group("/posts")
			{
				posts.POST("", deps.PostHandler.Create)
				posts.GET("", deps.PostHandler.List)
				posts.GET("/:id", deps.PostHandler.Get)
				posts.PUT("/:id", deps.PostHandler.Update)
				posts.DELETE("/:id", deps.PostHandler.Delete)
			}
		}
	}

	engine.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, 40400, "route not found")
	})
}
