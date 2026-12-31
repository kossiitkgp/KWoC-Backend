package utils

import (
	"github.com/kossiitkgp/kwoc-backend/v2/models"

	"gorm.io/gorm"
)

// Approval states from #169.
const (
	ApprovalStatusAwaiting = 0
	ApprovalStatusApproved = 1
)

// BackfillApprovalStatus sets approval_status to approved for projects that were
// already approved before the column existed. It only touches rows that are
// approved but still marked 0, so running it repeatedly is safe.
func BackfillApprovalStatus(db *gorm.DB) error {
	return db.Model(&models.Project{}).
		Where("project_status = ? AND approval_status = ?", true, ApprovalStatusAwaiting).
		Update("approval_status", ApprovalStatusApproved).Error
}
