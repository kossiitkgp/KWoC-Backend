package controllers_test

import (
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"
)

// Test that the backfill marks approved projects as approved and leaves unapproved ones alone.
func TestBackfillApprovalStatus(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	modelMentor := models.Mentor{
		Name:     "TestMentor",
		Email:    "backfilltest@cool.com",
		Username: getTestUsername(),
	}
	db.Table("mentors").Create(&modelMentor)

	mentorID := int32(modelMentor.ID)

	approved := generateTestProjects(1, false, true)[0]
	approved.MentorId = mentorID
	approved.SecondaryMentorId = &mentorID
	approved.ApprovalStatus = 0 // simulate a row created before the column existed
	db.Table("projects").Create(&approved)

	unapproved := generateTestProjects(1, false, false)[0]
	unapproved.MentorId = mentorID
	unapproved.SecondaryMentorId = &mentorID
	db.Table("projects").Create(&unapproved)

	if err := utils.BackfillApprovalStatus(db); err != nil {
		t.Fatalf("BackfillApprovalStatus returned an error: %v", err)
	}

	var gotApproved, gotUnapproved models.Project
	db.Table("projects").Where("id = ?", approved.ID).First(&gotApproved)
	db.Table("projects").Where("id = ?", unapproved.ID).First(&gotUnapproved)

	if gotApproved.ApprovalStatus != utils.ApprovalStatusApproved {
		t.Fatalf("approved project has approval_status %d, expected %d", gotApproved.ApprovalStatus, utils.ApprovalStatusApproved)
	}
	if gotUnapproved.ApprovalStatus != utils.ApprovalStatusAwaiting {
		t.Fatalf("unapproved project has approval_status %d, expected %d", gotUnapproved.ApprovalStatus, utils.ApprovalStatusAwaiting)
	}

	// Running it again must not change anything.
	if err := utils.BackfillApprovalStatus(db); err != nil {
		t.Fatalf("second BackfillApprovalStatus call returned an error: %v", err)
	}
}
