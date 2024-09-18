package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func StepsCreate(c *gin.Context) {
	type request struct {
		Name string `json:"name"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var pipeline model.Pipeline
	if err := database.DB.Where("uuid=?", c.Param("pipeline_uuid")).First(&pipeline).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	step := model.Step{
		Name:       req.Name,
		PipelineId: pipeline.ID,
	}

	if err := database.DB.Create(&step).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, step)
}

func StepsUpdateSource(c *gin.Context) {
	type request struct {
		Source string `json:"source"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var step model.Step
	if err := database.DB.Where("uuid=?", c.Param("uuid")).First(&step).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	if err := database.DB.Model(&step).Update("source", req.Source).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	c.JSON(http.StatusOK, step)
}
