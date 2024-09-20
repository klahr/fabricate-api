// SPDX-License-Identifier: GPL-2.0-or-later
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Auth struct {
	AccessTokenLifetime  int64  `yaml:"access-token-lifetime"`
	ClientId             string `yaml:"client-id"`
	Hash                 string `yaml:"hash"`
	HashingSecret        string `yaml:"hashing-secret"`
	RefreshTokenLifetime int64  `yaml:"refresh-token-lifetime"`
}

type App struct {
	Address         string `yaml:"address"`
	Dsn             string `yaml:"dsn"`
	FabricateBinary string `yaml:"fabricate-binary"`
	Mode            string `yaml:"mode"`
	Auth            Auth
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
