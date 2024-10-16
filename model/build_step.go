package model

type BuildStep struct {
	Default
	Name   string `json:"name"`
	Source string `json:"source"`
}
