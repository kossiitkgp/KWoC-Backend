package controllers_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/models"
)

// Test that an unknown username returns 404.
func TestShareStudentPageNotFound(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	req, _ := http.NewRequest("GET", "/share/"+getTestUsername(), nil)
	res := executeRequest(req, db)

	expectStatusCodeToBe(t, res, http.StatusNotFound)
}

// Test that a known student gets Open Graph tags with their stats.
func TestShareStudentPageOK(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	username := getTestUsername()
	student := models.Student{
		Name:        "TestStudent",
		Username:    username,
		PullCount:   3,
		CommitCount: 12,
	}
	db.Table("students").Create(&student)

	req, _ := http.NewRequest("GET", "/share/"+username, nil)
	res := executeRequest(req, db)

	expectStatusCodeToBe(t, res, http.StatusOK)

	body := res.Body.String()
	checks := []string{
		fmt.Sprintf(`property="og:title" content="TestStudent (@%s) on KWoC"`, username),
		`property="og:description" content="3 merged PRs and 12 commits contributed through Kharagpur Winter of Code."`,
		`property="og:type" content="profile"`,
	}
	for _, want := range checks {
		if !strings.Contains(body, want) {
			t.Errorf("share page missing %q", want)
		}
	}
}
