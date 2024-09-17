// SPDX-License-Identifier: GPL-2.0-or-later
package model

type BuildStep struct {
	Default
	Enabled    bool   `json:"enabled"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	PipelineId int64  `json:"-"`
}
