// SPDX-License-Identifier: GPL-2.0-or-later
package model

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Pipeline struct {
	Default
	WorkspaceId uint   `json:"-" gorm:"not null;index;"`
	Steps       []Step `json:"steps"`
}

func (p *Pipeline) BeforeDelete(tx *gorm.DB) error {
	tx.Clauses(clause.Returning{}).Where("pipeline_id=?", p.ID).Delete(&Step{})
	return nil
}
