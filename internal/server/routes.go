package router

import (
	"hello_world/internal/handler"
	"hello_world/internal/repository"
	"hello_world/internal/service"

	"github.com/gin-gonic/gin"
	"net/http"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.GET("/", s.HelloWorldHandler)

	r.GET("/health", s.healthHandler)

	gormDB := s.db.GetDB()
	api := r.Group("/api/v1")

	userRepo := repository.NewUserRepo(gormDB)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	{
		user := api.Group("/user")
		{
			user.GET("", userHandler.GetUsers)
		}
	}

	authRepo := repository.NewAuthRepo(gormDB)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	{
		auth := api.Group("/auth")
		{
			auth.GET("", authHandler.GetAuths)
		}
	}

	return r
}

func (s *Server) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, s.db.Health())
}
