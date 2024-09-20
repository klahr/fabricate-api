package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func OrganizationCreate(c *gin.Context) {
	type request struct {
		Name string `json:"name"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var account model.Account
	if err := database.DB.Where("uuid=?", c.GetString("account_uuid")).First(&account).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	organization := model.Organization{
		Name:      req.Name,
		AccountId: account.ID,
	}

	if err := database.DB.Create(&organization).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, organization)
}
