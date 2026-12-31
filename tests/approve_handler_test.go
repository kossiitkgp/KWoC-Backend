package controllers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"

	"gorm.io/gorm"
)

// callApproveHandler runs ApproveProject directly with the context values the login
// middleware would normally set. This skips the GitHub admin lookup.
func callApproveHandler(db *gorm.DB, id string, isAdmin bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/project/"+id+"/approve/", nil)
	ctx := context.WithValue(req.Context(), middleware.APP_CTX_KEY, &middleware.App{Db: db})
	ctx = context.WithValue(ctx, middleware.LOGIN_CTX_IS_ADMIN_KEY, isAdmin)
	req = mux.SetURLVars(req.WithContext(ctx), map[string]string{"id": id})

	rr := httptest.NewRecorder()
	controllers.ApproveProject(rr, req)
	return rr
}

// createApprovalTestProject inserts one project with the given approval flag and returns its ID.
func createApprovalTestProject(t *testing.T, db *gorm.DB, approved bool) uint {
	t.Helper()

	mentor := models.Mentor{
		Name:     "TestMentor",
		Email:    "approvehandler@cool.com",
		Username: getTestUsername(),
	}
	if err := db.Table("mentors").Create(&mentor).Error; err != nil {
		t.Fatalf("Could not create test mentor: %v", err)
	}

	mentorID := int32(mentor.ID)
	project := generateTestProjects(1, false, approved)[0]
	project.MentorId = mentorID
	project.SecondaryMentorId = &mentorID
	if err := db.Table("projects").Create(&project).Error; err != nil {
		t.Fatalf("Could not create test project: %v", err)
	}

	return project.ID
}

func uintToString(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

// A non-numeric project ID must be rejected with 400.
func TestApproveProjectInvalidID(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	res := callApproveHandler(db, "abc", true)
	expectStatusCodeToBe(t, res, http.StatusBadRequest)
}

// Approving an already approved project must return 400.
func TestApproveProjectAlreadyApproved(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	id := createApprovalTestProject(t, db, true)
	res := callApproveHandler(db, uintToString(id), true)
	expectStatusCodeToBe(t, res, http.StatusBadRequest)
}

// Approving an unapproved project must set both the boolean and the integer state.
func TestApproveProjectSetsBothStatusFields(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	id := createApprovalTestProject(t, db, false)
	res := callApproveHandler(db, uintToString(id), true)
	expectStatusCodeToBe(t, res, http.StatusOK)

	var stored models.Project
	if err := db.Table("projects").Where("id = ?", id).First(&stored).Error; err != nil {
		t.Fatalf("Could not fetch project after approval: %v", err)
	}
	if !stored.ProjectStatus {
		t.Fatalf("project_status is false after approval; expected true")
	}
	if stored.ApprovalStatus != utils.ApprovalStatusApproved {
		t.Fatalf("approval_status is %d after approval; expected %d", stored.ApprovalStatus, utils.ApprovalStatusApproved)
	}
}
