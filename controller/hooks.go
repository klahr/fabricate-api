package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func HooksCreate(c *gin.Context) {
	type request struct {
		When string `json:"when"`
		Url  string `json:"url"`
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

	hook := model.Hook{
		When:      req.When,
		Url:       req.Url,
		ProjectId: project.ID,
	}

	if err := database.DB.Create(&hook).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, hook)
}
