package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func ItemsCreate(c *gin.Context) {
	type request struct {
		Source          string `json:"source"`
		TargetDirectory string `json:"target-directory"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var workspace model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("workspace_uuid")).First(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	item := model.Item{
		Source:          req.Source,
		TargetDirectory: req.TargetDirectory,
		WorkspaceId:     workspace.ID,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, item)
}
