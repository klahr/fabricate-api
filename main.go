// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/model"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT)
	go func() {
		s := <-sigc
		print(s.String())
		os.Exit(0)
	}()

	configFilename := flag.String("config", "", "config filename")
	flag.Parse()
	if err := config.SetupAppConfig(*configFilename); err != nil {
		os.Exit(1)
	}

	dsn := config.AppConfig.Dsn
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&model.Workspace{})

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
