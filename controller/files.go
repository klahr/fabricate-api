package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func FilesCreate(c *gin.Context) {
	type request struct {
		Source          string `json:"source"`
		TargetDirectory string `json:"target_directory"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var project model.Project
	if err := database.DB.Where("uuid=?", c.Param("project_uuid")).First(&project).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	file := model.File{
		Source:          req.Source,
		TargetDirectory: req.TargetDirectory,
		ProjectId:       project.ID,
	}

	if err := database.DB.Create(&file).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, file)
}
