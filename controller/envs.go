package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func EnvsCreate(c *gin.Context) {
	type request struct {
		Name  string `json:"name"`
		Value string `json:"value"`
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

	env := model.Env{
		Name:        req.Name,
		Value:       req.Value,
		WorkspaceId: workspace.ID,
	}

	if err := database.DB.Create(&env).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, env)
}

func EnvsDelete(c *gin.Context) {
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Delete(&model.Env{}).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
