package controllers_test

import (
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
	"github.com/kossiitkgp/kwoc-backend/v2/models"
)

// Test unauthenticated request to /admin/stats/
func TestAdminStatsNoAuth(t *testing.T) {
	testRequestNoAuth(t, "GET", "/admin/stats/")
}

// Test request to /admin/stats/ with invalid jwt
func TestAdminStatsInvalidAuth(t *testing.T) {
	testRequestInvalidAuth(t, "GET", "/admin/stats/")
}

// Test that CountAdminStats reports the right deltas for seeded rows.
// It compares before and after counts, so leftover rows from other tests don't matter.
func TestCountAdminStats(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	before, err := controllers.CountAdminStats(db)
	if err != nil {
		t.Fatalf("CountAdminStats before seeding failed: %v", err)
	}

	students := []models.Student{
		// passed mid and end, submitted blog
		{Username: getTestUsername(), PassedMidEvals: true, PassedEndEvals: true, BlogLink: "https://example.com/blog-a"},
		// passed mid only, no blog
		{Username: getTestUsername(), PassedMidEvals: true, PassedEndEvals: false, BlogLink: ""},
		// passed neither, no blog
		{Username: getTestUsername(), PassedMidEvals: false, PassedEndEvals: false, BlogLink: ""},
	}
	db.Table("students").Create(&students)

	mentors := []models.Mentor{
		{Username: getTestUsername(), Name: "TestMentor", Email: "mentor1@cool.com"},
		{Username: getTestUsername(), Name: "TestMentor", Email: "mentor2@cool.com"},
	}
	db.Table("mentors").Create(&mentors)

	after, err := controllers.CountAdminStats(db)
	if err != nil {
		t.Fatalf("CountAdminStats after seeding failed: %v", err)
	}

	if got := after.RegisteredStudents - before.RegisteredStudents; got != 3 {
		t.Errorf("registered_students: expected +3, got +%d", got)
	}
	if got := after.RegisteredMentors - before.RegisteredMentors; got != 2 {
		t.Errorf("registered_mentors: expected +2, got +%d", got)
	}
	if got := after.BlogSubmissions - before.BlogSubmissions; got != 1 {
		t.Errorf("blog_submissions: expected +1, got +%d", got)
	}
	if got := after.PassedMidEvals - before.PassedMidEvals; got != 2 {
		t.Errorf("passed_mid_evals: expected +2, got +%d", got)
	}
	if got := after.PassedEndEvals - before.PassedEndEvals; got != 1 {
		t.Errorf("passed_end_evals: expected +1, got +%d", got)
	}
	if got := after.NotPassedEndEvals - before.NotPassedEndEvals; got != 2 {
		t.Errorf("not_passed_end_evals: expected +2, got +%d", got)
	}
}
