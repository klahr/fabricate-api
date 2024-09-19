// SPDX-License-Identifier: GPL-2.0-or-later
package model

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Workspace struct {
	Default
	Name            string       `json:"name" gorm:"type:varchar(64)"`
	Envs            []Env        `json:"envs"`
	Image           string       `json:"image" gorm:"type:varchar(64)"`
	Packages        []Package    `json:"packages"`
	Repositories    []Repository `json:"repositories"`
	Pipeline        Pipeline     `json:"pipeline" gorm:"constraint:OnDelete:CASCADE;"`
	OutputDirectory string       `json:"output-directory" gorm:"type:varchar(256)"`
	Extensions      []Extension  `json:"extensions"`
	Hooks           []Hook       `json:"hooks"`
	Items           []Item       `json:"items"`
	Mounts          []Mount      `json:"mounts"`
}

func (w *Workspace) BeforeDelete(tx *gorm.DB) error {
	// HARD DELETE: tx.Unscoped().Where("workspace_id=?", w.ID).Delete(&Env{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Env{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Repository{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Package{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Pipeline{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Hook{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Extension{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Mount{})
	tx.Clauses(clause.Returning{}).Where("workspace_id=?", w.ID).Delete(&Item{})
	return nil
}
