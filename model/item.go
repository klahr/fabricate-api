// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Item struct {
	Default
	Source          string `json:"source"`
	TargetDirectory string `json:"target_directory"`
	ArtifactId      int64  `json:"-"`
}
