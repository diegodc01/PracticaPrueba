package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicaPrueba/internal/responses"
)

func Health(c *gin.Context) {
	response := responses.DefaultResponse()

	c.JSON(http.StatusOK, response)
}

func Saludo(c *gin.Context) {
	response := responses.PostResponse()
	c.JSON(http.StatusOK, response)
}
