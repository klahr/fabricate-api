package controller

import (
	"log"
	"net/http"
	"os/exec"

	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func WorkspacesCreate(c *gin.Context) {
	type request struct {
		Name  string `json:"name"`
		Image string `json:"image"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	workspace := model.Workspace{
		Name:  req.Name,
		Image: req.Image,
	}

	if err := database.DB.Create(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusCreated, workspace)
}

func WorkspacesDelete(c *gin.Context) {
	var workspace model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Find(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	database.DB.Delete(&workspace)

	c.Status(http.StatusNoContent)
}

func WorkspacesGet(c *gin.Context) {
	var workspaces []model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Preload("Envs").Preload("Repositories").Find(&workspaces).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspaces)
}

func Workspaces(c *gin.Context) {
	var workspaces []model.Workspace
	if err := database.DB.Preload("Envs").Preload("Repositories").Find(&workspaces).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspaces)
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WorkspacesRun(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to upgrade WebSocket:", err)
		return
	}
	defer conn.Close()

	cmd := exec.Command("ping", "-c", "5", "google.com")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Println("Failed to get stdout pipe:", err)
		return
	}

	if err := cmd.Start(); err != nil {
		log.Println("Failed to start command:", err)
		return
	}

	buf := make([]byte, 1024)
	for {
		n, err := stdout.Read(buf)
		if n > 0 {
			err := conn.WriteMessage(websocket.TextMessage, buf[:n])
			if err != nil {
				log.Println("Failed to send message:", err)
				return
			}
		}
		if err != nil {
			break
		}
	}

	if err := cmd.Wait(); err != nil {
		log.Println("Command execution error:", err)
		return
	}
}
