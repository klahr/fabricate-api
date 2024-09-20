// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func main() {
	f, err := os.OpenFile("fabricate.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	mw := io.MultiWriter(os.Stdout, f)
	log.SetOutput(mw)

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT)
	go func() {
		s := <-sigc
		log.Println(s.String())
		os.Exit(0)
	}()

	configFilename := flag.String("config", "", "config filename")
	flag.Parse()
	if err := config.SetupAppConfig(*configFilename); err != nil {
		os.Exit(1)
	}

	dsn := config.AppConfig.Dsn
	database.Setup(dsn, 0)
	database.DB.AutoMigrate(
		&model.Account{},
		&model.ApiKey{},
		&model.Workspace{},
		&model.Env{},
		&model.Package{},
		&model.Pipeline{},
		&model.Step{},
		&model.Extension{},
		&model.Mount{},
		&model.Step{},
		&model.Hook{},
		&model.Item{},
		&model.Repository{})

	gin.SetMode(config.AppConfig.Mode)
	r := gin.New()
	r.SetTrustedProxies([]string{})
	r.Use(gzip.Gzip(gzip.DefaultCompression))
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type")
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	RegisterRoutes(r)

	r.Run(config.AppConfig.Address)
}
