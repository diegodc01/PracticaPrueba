package bootstrap

import (
	"practicaPrueba/internal/config"
	"practicaPrueba/internal/routes"

	"github.com/gin-gonic/gin"
)

func Run() {

	r := gin.Default()

	cfg := config.Load()
	routes.RegisterRoutes(r)

	r.Run(":" + cfg.SvcPort) // localhost:8080
}
