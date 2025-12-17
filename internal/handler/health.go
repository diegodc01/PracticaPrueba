package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicaPrueba/internal/domain"
	"practicaPrueba/internal/responses"
)

func Health(c *gin.Context) {
	response := responses.DefaultResponse()

	c.JSON(http.StatusOK, response)
}

func Saludo(c *gin.Context) {

	req := domain.PostRequest{}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	response := responses.PostResponse(req)
	c.JSON(http.StatusOK, response)
}
