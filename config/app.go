// SPDX-License-Identifier: GPL-2.0-or-later
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type App struct {
	Address         string `yaml:"address"`
	Dsn             string `yaml:"dsn"`
	FabricateBinary string `yaml:"fabricate-binary"`
	Mode            string `yaml:"mode"`
}

func (a *App) Parse(data []byte) error {
	return yaml.Unmarshal(data, a)
}

var AppConfig *App

func SetupAppConfig(filename string) error {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	AppConfig = new(App)
	if err := AppConfig.Parse(raw); err != nil {
		return err
	}
	return nil
}
