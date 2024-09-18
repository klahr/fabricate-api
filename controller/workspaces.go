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
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	workspace := model.Workspace{
		Name:  req.Name,
		Image: req.Image,
	}

	if err := database.DB.Create(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, workspace)
}

func WorkspacesGet(c *gin.Context) {
	var workspaces []model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Find(&workspaces).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspaces)
}
func Workspaces(c *gin.Context) {
	var workspaces []model.Workspace
	if err := database.DB.Find(&workspaces).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspaces)
}
