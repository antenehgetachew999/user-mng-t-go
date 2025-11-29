package router

import (
"go-clean-template-full/internal/handler"
"go-clean-template-full/internal/infrastructure"
"go-clean-template-full/internal/middleware"
"go-clean-template-full/internal/repository"
"go-clean-template-full/internal/service"

"net/http"

"github.com/gin-gonic/gin"
"go.uber.org/zap"
"gorm.io/gorm"
)

func SetupRouter(cfg *infrastructure.AppConfig, logger *zap.Logger, db *gorm.DB) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery())
    r.Use(middleware.RequestLogger(logger))
    r.Use(middleware.ErrorHandler())

    // health
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    r.GET("/ready", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"ready": true})
    })

    // wire up user routes
    userRepo := repository.NewUserRepository(db)
    userService := service.NewUserService(userRepo)
    userHandler := handler.NewUserHandler(userService)

    api := r.Group("/api")
    {
        api.GET("/users/:id", userHandler.GetUser)
        api.POST("/users", userHandler.CreateUser)
    }

    // swagger placeholder route (static yaml)
    r.GET("/swagger.yaml", func(c *gin.Context) {
        c.File("./docs/swagger.yaml")
    })

    return r
}
