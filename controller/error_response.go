package controller

import "github.com/gin-gonic/gin"

type ErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func RespondWithError(c *gin.Context, status, code int, message string) {
	c.JSON(status, ErrorResponse{
		Message: message,
		Code:    code,
	})
	c.Abort()
}
