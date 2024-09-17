// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	type response struct {
		Status string `json:"status"`
	}

	c.JSON(http.StatusOK, response{
		Status: "healthy",
	})
}

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", Health)
}
