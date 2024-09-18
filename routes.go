// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"git.sr.ht/~klahr/fabricate-api/controller"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", controller.Health)

	r.GET("/v1/workspaces", controller.Workspaces)
	r.GET("/v1/workspaces/:uuid", controller.WorkspacesGet)
	r.POST("/v1/workspaces", controller.WorkspacesCreate)

	r.GET("/v1/workspaces/:uuid/repositories")
	r.GET("/v1/workspaces/:uuid/repositories/:repository_uuid")
	r.POST("/v1/workspaces/:uuid/repositories")
}
