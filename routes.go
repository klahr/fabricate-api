// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"git.sr.ht/~klahr/fabricate-api/controller"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", controller.Health)

	r.POST("/v1/auth", controller.Auth)

	r.POST("/v1/api-keys", controller.ApiKeys)

	r.GET("/v1/workspaces", controller.Workspaces)
	r.GET("/v1/workspaces/:uuid", controller.WorkspacesGet)
	r.POST("/v1/workspaces", controller.WorkspacesCreate)
	r.DELETE("/v1/workspaces/:uuid", controller.Delete[model.Workspace]())
	r.GET("/v1/workspaces/:uuid/run", controller.WorkspacesRun)

	r.POST("/v1/workspaces/:workspace_uuid/envs", controller.EnvsCreate)
	r.DELETE("/v1/envs/:uuid", controller.Delete[model.Env]())

	r.POST("/v1/workspaces/:workspace_uuid/repositories", controller.RepositoriesCreate)
	r.DELETE("/v1/repositories/:uuid", controller.Delete[model.Repository]())

	r.POST("/v1/workspaces/:workspace_uuid/packages", controller.PackagesCreate)
	r.DELETE("/v1/packages/:uuid", controller.Delete[model.Package]())

	r.POST("/v1/pipelines/:pipeline_uuid/steps", controller.StepsCreate)
	r.PATCH("/v1/steps/:uuid/source", controller.StepsUpdateSource)
	r.DELETE("/v1/steps/:uuid", controller.Delete[model.Step]())

	r.POST("/v1/workspaces/:workspace_uuid/items", controller.ItemsCreate)
	r.DELETE("/v1/items/:uuid", controller.Delete[model.Item]())

	r.POST("/v1/workspaces/:workspace_uuid/mounts", controller.MountsCreate)
	r.DELETE("/v1/mounts/:uuid", controller.Delete[model.Mount]())

	r.POST("/v1/workspaces/:workspace_uuid/hooks", controller.HooksCreate)
	r.DELETE("/v1/hook/:uuid", controller.Delete[model.Hook]())

	r.POST("/v1/workspaces/:workspace_uuid/extensions", controller.ExtensionsCreate)
	r.DELETE("/v1/extensions/:uuid", controller.Delete[model.Extension]())

	r.POST("/v1/accounts", controller.Accounts)

	// r.GET("/v1/workspaces/:workspace_uuid/repositories")
	// r.GET("/v1/workspaces/:workspace_uuid/repositories/:uuid")
	// r.POST("/v1/workspaces/:workspace_uuid/repositories")
}
