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
	r.DELETE("/v1/workspaces/:uuid", controller.WorkspacesDelete)
	r.GET("/v1/workspaces/:uuid/run", controller.WorkspacesRun)

	r.POST("/v1/workspaces/:workspace_uuid/envs", controller.EnvsCreate)
	r.DELETE("/v1/envs/:uuid", controller.EnvsDelete)

	r.POST("/v1/workspaces/:workspace_uuid/repositories", controller.RepositoriesCreate)
	r.DELETE("/v1/repositories/:uuid", controller.RepositoryDelete)

	r.POST("/v1/workspaces/:workspace_uuid/packages", controller.PackagesCreate)
	r.DELETE("/v1/packages/:uuid", controller.PackagesDelete)

	r.POST("/v1/pipelines/:pipeline_uuid/steps", controller.StepsCreate)
	r.PATCH("/v1/steps/:uuid/source", controller.StepsUpdateSource)

	// r.GET("/v1/workspaces/:workspace_uuid/repositories")
	// r.GET("/v1/workspaces/:workspace_uuid/repositories/:uuid")
	// r.POST("/v1/workspaces/:workspace_uuid/repositories")
}
