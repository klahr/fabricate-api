package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func RepositoriesCreate(c *gin.Context) {
	type request struct {
		Uri string `json:"uri"`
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

	repository := model.Repository{
		Uri:         req.Uri,
		WorkspaceId: workspace.ID,
	}

	if err := database.DB.Create(&repository).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, repository)
}

func RepositoryDelete(c *gin.Context) {
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Delete(&model.Repository{}).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
