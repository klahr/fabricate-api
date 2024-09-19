package controller

import (
	"io/ioutil"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"time"

	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/fabricate"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gopkg.in/yaml.v3"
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
		Name:     req.Name,
		Image:    req.Image,
		Pipeline: model.Pipeline{},
	}

	if err := database.DB.Create(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	workspace.Pipeline.WorkspaceId = workspace.ID
	if err := database.DB.Model(&workspace).Association("Pipeline").Append(&workspace.Pipeline); err != nil {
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
	var workspace model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Preload("Envs").Preload("Repositories").Preload("Packages").Preload("Pipeline").Preload("Hooks").Preload("Extensions").Preload("Items").Preload("Mounts").Find(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspace)
}

func Workspaces(c *gin.Context) {
	var workspaces []model.Workspace
	if err := database.DB.Preload("Envs").Preload("Repositories").Preload("Packages").Preload("Pipeline").Preload("Hooks").Preload("Extensions").Preload("Items").Preload("Mounts").Find(&workspaces).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, workspaces)
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func stripAnsiBytes(input []byte) []byte {
	re := regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	cleanString := re.ReplaceAllString(string(input), "")
	return []byte(cleanString)
}

func WorkspacesRun(c *gin.Context) {
	var workspace model.Workspace
	if err := database.DB.Where("uuid=?", c.Param("uuid")).Preload("Envs").Preload("Repositories").Preload("Packages").Preload("Pipeline.Steps").Preload("Hooks").Preload("Extensions").Preload("Items").Preload("Mounts").Find(&workspace).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}

	var f fabricate.Fabricate
	f.Image = workspace.Image
	f.Artifacts.OutputDirectory = workspace.OutputDirectory

	for _, i := range workspace.Items {
		f.Artifacts.Items = append(f.Artifacts.Items, fabricate.Item{
			Source:          i.Source,
			TargetDirectory: i.TargetDirectory,
		})
	}

	if len(workspace.Envs) > 0 {
		f.Env = make(map[string]string)
		for _, e := range workspace.Envs {
			f.Env[e.Name] = e.Value
		}
	}

	for _, r := range workspace.Repositories {
		f.Repositories = append(f.Repositories, r.Uri)
	}

	for _, r := range workspace.Packages {
		f.Packages = append(f.Packages, r.Name)
	}

	if len(workspace.Pipeline.Steps) > 0 {
		f.Pipeline = make(map[string]string)
		for _, s := range workspace.Pipeline.Steps {
			f.Pipeline[s.Name] = s.Source
		}
	}

	for _, e := range workspace.Extensions {
		f.Extensions = append(f.Extensions, e.Name)
	}

	for _, h := range workspace.Hooks {
		f.Hooks = append(f.Hooks, fabricate.Hook{
			When: h.When,
			Url:  h.Url,
		})
	}

	for _, m := range workspace.Mounts {
		f.Mounts = append(f.Mounts, fabricate.Mount{
			Source: m.Source,
			Target: m.Target,
		})
	}

	scriptFile, err := ioutil.TempFile("", "build-*.yaml")
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}
	defer scriptFile.Close()

	if script, err := yaml.Marshal(f); err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	} else {
		log.Println(string(script))
		if _, err := scriptFile.Write(script); err != nil {
			RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
			return
		}
	}

	log.Println(scriptFile.Name())

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("failed to upgrade websocket:", err)
		return
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Minute))
	conn.SetWriteDeadline(time.Now().Add(2 * time.Minute))

	cmd := exec.Command(config.AppConfig.FabricateBinary, "-ignore-system-update", "-ignore-default-packages", "-config", scriptFile.Name())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Println("failed to get stdout pipe:", err)
		return
	}

	if err := cmd.Start(); err != nil {
		log.Println("failed to start command:", err)
		return
	}

	buf := make([]byte, 1024)
	for {
		n, err := stdout.Read(buf)
		if n > 0 {
			err := conn.WriteMessage(websocket.TextMessage, stripAnsiBytes(buf[:n]))
			if err != nil {
				log.Println("failed to send message:", err)
				return
			}
		}
		if err != nil {
			break
		}
	}

	if err := cmd.Wait(); err != nil {
		log.Println("command execution error:", err)
		return
	}
}
