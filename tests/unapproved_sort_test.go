package controllers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/models"

	"gorm.io/gorm"
)

// callUnapprovedHandler runs FetchUnapprovedProjects directly with the context values the
// login middleware would set, so the admin GitHub lookup is skipped.
func callUnapprovedHandler(db *gorm.DB, query string, isAdmin bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/project/unapproved/"+query, nil)
	ctx := context.WithValue(req.Context(), middleware.APP_CTX_KEY, &middleware.App{Db: db})
	ctx = context.WithValue(ctx, middleware.LOGIN_CTX_IS_ADMIN_KEY, isAdmin)

	rr := httptest.NewRecorder()
	controllers.FetchUnapprovedProjects(rr, req.WithContext(ctx))
	return rr
}

// seedSortTestProject inserts one project with the given approval flag and creation time.
func seedSortTestProject(t *testing.T, db *gorm.DB, approved bool, createdAt time.Time) uint {
	t.Helper()

	mentor := models.Mentor{
		Name:     "TestMentor",
		Email:    "sorttest@cool.com",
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
	if err := db.Table("projects").Where("id = ?", project.ID).Update("created_at", createdAt).Error; err != nil {
		t.Fatalf("Could not set created_at: %v", err)
	}

	return project.ID
}

// decodeProjectIDs returns the IDs of the projects in a JSON response, in order.
func decodeProjectIDs(t *testing.T, rr *httptest.ResponseRecorder) []uint {
	t.Helper()

	var projects []controllers.Project
	if err := json.NewDecoder(rr.Body).Decode(&projects); err != nil {
		t.Fatalf("Could not decode response: %v", err)
	}

	ids := make([]uint, 0, len(projects))
	for _, p := range projects {
		ids = append(ids, p.Id)
	}
	return ids
}

// Unapproved projects come back oldest first when sort=oldest is set.
func TestUnapprovedSortOldestFirst(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	now := time.Now()
	newest := seedSortTestProject(t, db, false, now.Add(-1*time.Hour))
	oldest := seedSortTestProject(t, db, false, now.Add(-3*time.Hour))
	middle := seedSortTestProject(t, db, false, now.Add(-2*time.Hour))

	rr := callUnapprovedHandler(db, "?sort=oldest", true)
	expectStatusCodeToBe(t, rr, http.StatusOK)

	// Keep only the projects this test created, in the order returned.
	ours := map[uint]bool{newest: true, oldest: true, middle: true}
	var got []uint
	for _, id := range decodeProjectIDs(t, rr) {
		if ours[id] {
			got = append(got, id)
		}
	}

	want := []uint{oldest, middle, newest}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// Without sort, approved projects are excluded and unapproved ones are returned.
func TestUnapprovedDefaultExcludesApproved(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	now := time.Now()
	approved := seedSortTestProject(t, db, true, now.Add(-1*time.Hour))
	unapproved := seedSortTestProject(t, db, false, now.Add(-1*time.Hour))

	rr := callUnapprovedHandler(db, "", true)
	expectStatusCodeToBe(t, rr, http.StatusOK)

	seen := map[uint]bool{}
	for _, id := range decodeProjectIDs(t, rr) {
		seen[id] = true
	}
	if !seen[unapproved] {
		t.Fatalf("unapproved project %d missing from default response", unapproved)
	}
	if seen[approved] {
		t.Fatalf("approved project %d appeared in the unapproved list", approved)
	}
}

// An unknown sort value is rejected with 400 rather than silently ignored.
func TestUnapprovedRejectsUnknownSort(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	rr := callUnapprovedHandler(db, "?sort=bogus", true)
	expectStatusCodeToBe(t, rr, http.StatusBadRequest)
}
