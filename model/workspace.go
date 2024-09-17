// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Workspace struct {
	Default
	Name         string       `json:"name"`
	Envs         []Env        `json:"envs"`
	Image        string       `json:"image"`
	Packages     []Package    `json:"packages"`
	Repositories []Repository `json:"repositories"`
}
