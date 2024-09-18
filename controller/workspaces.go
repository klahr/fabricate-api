package controller

import "github.com/gin-gonic/gin"

func WorkspacesCreate(c *gin.Context) {
	type request struct {
		Name string `json:"name"`
	}
}
