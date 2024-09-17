// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Artifact struct {
	Default
	Name            string `json:"name"`
	OutputDirectory string `json:"output_directory"`
	WorkspaceId     int64  `json:"-"`
}
