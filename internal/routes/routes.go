package routes

import (
	"github.com/gin-gonic/gin"
	"practicaPrueba/internal/handler"
)

func RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		api.GET("/health", handler.Health)
		api.POST("/saludo", handler.Saludo)
	}
}
