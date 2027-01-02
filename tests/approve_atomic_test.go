package controllers_test

import (
	"net/http"
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"
)

// Approving a project that does not exist must return 404, not 500.
func TestApproveProjectMissingReturns404(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	res := callApproveHandler(db, "999999999", true)
	expectStatusCodeToBe(t, res, http.StatusNotFound)
}

// Approving a soft-deleted project must return 404 and leave it untouched.
func TestApproveProjectSoftDeletedReturns404(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	id := createApprovalTestProject(t, db, false)
	if err := db.Delete(&models.Project{}, id).Error; err != nil {
		t.Fatalf("Could not soft-delete test project: %v", err)
	}

	res := callApproveHandler(db, uintToString(id), true)
	expectStatusCodeToBe(t, res, http.StatusNotFound)

	var stored models.Project
	if err := db.Unscoped().Table("projects").Where("id = ?", id).First(&stored).Error; err != nil {
		t.Fatalf("Could not read soft-deleted project: %v", err)
	}
	if stored.ProjectStatus || stored.ApprovalStatus != utils.ApprovalStatusAwaiting {
		t.Fatalf("soft-deleted project was modified: project_status=%v approval_status=%d", stored.ProjectStatus, stored.ApprovalStatus)
	}
}

// Approving twice: the second call returns 400 and the row keeps the first approval's state.
func TestApproveProjectTwiceLeavesRowUnchanged(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	id := createApprovalTestProject(t, db, false)

	first := callApproveHandler(db, uintToString(id), true)
	expectStatusCodeToBe(t, first, http.StatusOK)

	second := callApproveHandler(db, uintToString(id), true)
	expectStatusCodeToBe(t, second, http.StatusBadRequest)

	var stored models.Project
	if err := db.Table("projects").Where("id = ?", id).First(&stored).Error; err != nil {
		t.Fatalf("Could not fetch project: %v", err)
	}
	if !stored.ProjectStatus || stored.ApprovalStatus != utils.ApprovalStatusApproved {
		t.Fatalf("row changed on second approve: project_status=%v approval_status=%d", stored.ProjectStatus, stored.ApprovalStatus)
	}
}
