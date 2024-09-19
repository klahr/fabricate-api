package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/database"
	"github.com/gin-gonic/gin"
)

func Delete[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var m T
		if err := database.DB.Where("uuid=?", c.Param("uuid")).Delete(&m).Error; err != nil {
			RespondWithError(c, http.StatusNotFound, -1, err.Error())
			return
		}
		database.DB.Delete(&m)

		c.Status(http.StatusNoContent)
	}
}
