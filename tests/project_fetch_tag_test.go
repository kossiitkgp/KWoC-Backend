package controllers_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
	"github.com/kossiitkgp/kwoc-backend/v2/models"
)

func TestFetchAllProjectsTagFilter(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	// Projects need an existing mentor because of the foreign key constraints
	modelMentor := models.Mentor{Username: getTestUsername()}
	if err := db.Table("mentors").Create(&modelMentor).Error; err != nil {
		t.Fatalf("Could not create test mentor: %v", err)
	}
	mentorId := int32(modelMentor.ID)

	testProjects := generateTestProjects(5, false, true)
	testProjects[0].Tags = "go, backend"
	testProjects[1].Tags = "python,web"
	testProjects[2].Tags = "Golang, cli" // must NOT match the tag "go"
	testProjects[3].Tags = "Go , tools"  // matches "go" (case and spaces ignored)
	testProjects[4].Tags = "go"
	testProjects[4].ProjectStatus = false // unapproved, must never be returned

	for i := range testProjects {
		testProjects[i].Mentor = modelMentor
		testProjects[i].MentorId = mentorId
		testProjects[i].SecondaryMentorId = &mentorId
	}

	if err := db.Table("projects").Create(testProjects).Error; err != nil {
		t.Fatalf("Could not create test projects: %v", err)
	}

	// Names of the projects at the given indexes, sorted
	names := func(indexes ...int) []string {
		result := make([]string, 0)
		for _, i := range indexes {
			result = append(result, testProjects[i].Name)
		}
		sort.Strings(result)
		return result
	}

	// Names of the projects returned for a request URL, sorted
	fetchNames := func(url string) []string {
		req, _ := http.NewRequest("GET", url, nil)
		res := executeRequest(req, db)

		var resProjects []controllers.Project
		_ = json.NewDecoder(res.Body).Decode(&resProjects)

		result := make([]string, 0)
		for _, p := range resProjects {
			result = append(result, p.Name)
		}
		sort.Strings(result)
		return result
	}

	testCases := []struct {
		description string
		url         string
		expected    []string
	}{
		{"no tag returns all approved projects", "/project/", names(0, 1, 2, 3)},
		{"empty tag returns all approved projects", "/project/?tag=", names(0, 1, 2, 3)},
		{"matching tag", "/project/?tag=go", names(0, 3)},
		{"tag match is case-insensitive", "/project/?tag=GO", names(0, 3)},
		{"another tag", "/project/?tag=python", names(1)},
		{"tag that nobody uses", "/project/?tag=rust", names()},
	}

	for _, tc := range testCases {
		got := fetchNames(tc.url)

		if !reflect.DeepEqual(got, tc.expected) {
			t.Fatalf("%s: GET %s returned %v, expected %v", tc.description, tc.url, got, tc.expected)
		}
	}
}
