package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"
)

// Test unauthenticated request to /project/{id}/approve/
func TestApproveProjectNoAuth(t *testing.T) {
	testRequestNoAuth(t, "POST", "/project/1/approve/")
}

// Test that a logged-in non-admin cannot approve a project, and the project stays unapproved.
func TestApproveProjectNonAdminRejected(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	setTestJwtSecretKey()
	defer unsetTestJwtSecretKey()

	// Seed a mentor and an unapproved project
	modelMentor := models.Mentor{
		Name:     "TestMentor",
		Email:    "approvetest@cool.com",
		Username: getTestUsername(),
	}
	db.Table("mentors").Create(&modelMentor)

	mentorID := int32(modelMentor.ID)
	project := generateTestProjects(1, false, false)[0]
	project.MentorId = mentorID
	project.SecondaryMentorId = &mentorID
	db.Table("projects").Create(&project)

	// Log in as a user who is not an admin
	testJwt, _ := utils.GenerateLoginJwtString(utils.LoginJwtFields{Username: getTestUsername()})

	req, _ := http.NewRequest("POST", fmt.Sprintf("/project/%d/approve/", project.ID), nil)
	req.Header.Add("Bearer", testJwt)
	res := executeRequest(req, db)

	expectStatusCodeToBe(t, res, http.StatusUnauthorized)
	expectResponseJSONBodyToBe(t, res, utils.HTTPMessage{
		StatusCode: http.StatusUnauthorized,
		Message:    "Error: Unauthorized access. Admins only.",
	})

	// The project must still be unapproved in the database
	var stored models.Project
	if err := db.Table("projects").Where("id = ?", project.ID).First(&stored).Error; err != nil {
		t.Fatalf("Could not fetch project after the request: %v", err)
	}
	if stored.ProjectStatus {
		t.Fatalf("Non-admin request approved project %d; it must stay unapproved", project.ID)
	}
}
