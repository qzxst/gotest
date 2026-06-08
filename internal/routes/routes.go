package routes

import (
	"gotest/internal/controller"
	"gotest/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.Use(middleware.LoggerToFileMiddleware())
	router.POST("/api/api.php", controller.NewController().Initialize())
}
