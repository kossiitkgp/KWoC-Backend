package controllers_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
	"github.com/kossiitkgp/kwoc-backend/v2/models"

	"gorm.io/gorm"
)

func createFetchAllMentorStatsRequest() *http.Request {
	req, _ := http.NewRequest(
		"GET",
		"/stats/mentors/",
		nil,
	)

	return req
}

func createMentorStatsTestMentor(t *testing.T, db *gorm.DB, name string) models.Mentor {
	t.Helper()

	mentor := models.Mentor{
		Name:     name,
		Email:    name + "@example.com",
		Username: getTestUsername(),
	}

	if err := db.Table("mentors").Create(&mentor).Error; err != nil {
		t.Fatalf("Could not create test mentor %s: %v", name, err)
	}

	return mentor
}

func createMentorStatsTestProject(
	t *testing.T,
	db *gorm.DB,
	mentor models.Mentor,
	secondaryMentor *models.Mentor,
	approved bool,
	commits, pulls, linesAdded, linesRemoved uint,
) models.Project {
	t.Helper()

	project := generateTestProjects(1, false, approved)[0]
	project.CommitCount = commits
	project.PullCount = pulls
	project.LinesAdded = linesAdded
	project.LinesRemoved = linesRemoved
	project.Mentor = mentor
	project.MentorId = int32(mentor.ID)

	if secondaryMentor != nil {
		secondaryMentorId := int32(secondaryMentor.ID)
		project.SecondaryMentor = *secondaryMentor
		project.SecondaryMentorId = &secondaryMentorId
	}

	if err := db.Table("projects").Create(&project).Error; err != nil {
		t.Fatalf("Could not create test project: %v", err)
	}

	return project
}

func TestFetchAllMentorStats(t *testing.T) {
	db := setTestDB()
	unsetTestDB(db) // start from empty tables
	defer unsetTestDB(db)

	mentorA := createMentorStatsTestMentor(t, db, "MentorA")
	mentorB := createMentorStatsTestMentor(t, db, "MentorB")
	mentorC := createMentorStatsTestMentor(t, db, "MentorC")
	mentorD := createMentorStatsTestMentor(t, db, "MentorD")

	// Mentor A: two approved projects (one of them has mentor D as secondary mentor)
	// and one unapproved project that must be ignored.
	createMentorStatsTestProject(t, db, mentorA, nil, true, 10, 3, 100, 20)
	createMentorStatsTestProject(t, db, mentorA, &mentorD, true, 5, 1, 50, 10)
	createMentorStatsTestProject(t, db, mentorA, nil, false, 1000, 1000, 1000, 1000)

	// Mentor B: one approved project and one approved project that was soft-deleted.
	createMentorStatsTestProject(t, db, mentorB, nil, true, 7, 9, 1, 2)
	deletedProject := createMentorStatsTestProject(t, db, mentorB, nil, true, 1000, 1000, 1000, 1000)
	if err := db.Delete(&models.Project{}, deletedProject.ID).Error; err != nil {
		t.Fatalf("Could not soft-delete test project: %v", err)
	}

	// Mentor C: only an unapproved project, so must not be listed.
	createMentorStatsTestProject(t, db, mentorC, nil, false, 50, 5, 500, 50)

	// Mentor D: only a secondary mentor, so must not be listed.

	req := createFetchAllMentorStatsRequest()
	res := executeRequest(req, db)

	expectStatusCodeToBe(t, res, http.StatusOK)

	var resStats []controllers.MentorStats
	if err := json.NewDecoder(res.Body).Decode(&resStats); err != nil {
		t.Fatalf("Error decoding the response of the /stats/mentors/ endpoint: %v", err)
	}

	// Ordered by pull count (descending): mentor B (9 pulls) before mentor A (4 pulls).
	expectedStats := []controllers.MentorStats{
		{
			Name:         mentorB.Name,
			Username:     mentorB.Username,
			ProjectCount: 1,
			PullCount:    9,
			CommitCount:  7,
			LinesAdded:   1,
			LinesRemoved: 2,
		},
		{
			Name:         mentorA.Name,
			Username:     mentorA.Username,
			ProjectCount: 2,
			PullCount:    4,
			CommitCount:  15,
			LinesAdded:   150,
			LinesRemoved: 30,
		},
	}

	if !reflect.DeepEqual(resStats, expectedStats) {
		t.Fatalf("The /stats/mentors/ endpoint returned %+v, expected %+v", resStats, expectedStats)
	}
}

func TestFetchAllMentorStatsEmpty(t *testing.T) {
	db := setTestDB()
	unsetTestDB(db) // start from empty tables
	defer unsetTestDB(db)

	req := createFetchAllMentorStatsRequest()
	res := executeRequest(req, db)

	expectStatusCodeToBe(t, res, http.StatusOK)

	var resStats []controllers.MentorStats
	_ = json.NewDecoder(res.Body).Decode(&resStats)

	// An empty JSON list must be returned, not null.
	if resStats == nil || len(resStats) != 0 {
		t.Fatalf("The /stats/mentors/ endpoint should return an empty list when there are no mentors, got %+v", resStats)
	}
}
