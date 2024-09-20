package controller

import (
	"net/http"
	"regexp"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"git.sr.ht/~klahr/fabricate-api/security"
	"github.com/gin-gonic/gin"
)

func Accounts(c *gin.Context) {
	type request struct {
		Username    string `json:"username"`
		DisplayName string `json:"display-name"`
		Password    string `json:"password"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	if err := database.DB.Where("username=?", req.Username).Take(&model.Account{}).Error; err == nil {
		RespondWithError(c, http.StatusConflict, -1, "username is taken")
		return
	}

	regex, _ := regexp.Compile(`^\w(?:[\w.#-]*\w){3,31}$`)
	if !regex.MatchString(req.Username) {
		RespondWithError(c, http.StatusUnprocessableEntity, -1, "invalid username")
		return
	}

	p := security.Password{}
	if err := p.Create(req.Password); err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	account := model.Account{
		Username:     req.Username,
		DisplayName:  req.DisplayName,
		Password:     p.Value,
		PasswordSalt: p.Salt,
	}

	if err := database.DB.Create(&account).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	c.JSON(http.StatusCreated, account)
}
