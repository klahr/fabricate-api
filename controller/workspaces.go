package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func WorkspacesCreate(c *gin.Context) {
	type request struct {
		Name  string `json:"name"`
		Image string `json:"image"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: err.Error(),
			Code:    -1,
		})
		return
	}

	workspace := model.Workspace{
		Name:  req.Name,
		Image: req.Image,
	}

	if err := database.DB.Create(&workspace).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: err.Error(),
			Code:    -1,
		})
		return
	}

	c.JSON(http.StatusCreated, workspace)
}
