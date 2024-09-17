// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Package struct {
	Default
	Name string `json:"name"`
}
