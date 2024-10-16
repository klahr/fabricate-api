package model

type Project struct {
	Default
	Name         string       `json:"name"`
	Image        string       `json:"image"`
	Packages     []Package    `json:"packages"`
	Repositories []Repository `json:"repositories"`
	Pipeline     []BuildStep  `json:"pipeline"`
	Env          []Env        `json:"env"`
	//Secrets
}
