package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	type response struct {
		Status string `json:"status"`
	}

	c.JSON(http.StatusOK, response{
		Status: "healthy",
	})
}
