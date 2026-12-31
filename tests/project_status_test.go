package controllers_test

import (
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/controllers"
)

// Test the mapping from the boolean approval flag to the #169 status codes.
func TestProjectStatusCode(t *testing.T) {
	testCases := []struct {
		name          string
		projectStatus bool
		expected      int
	}{
		{"approved project maps to approved", true, controllers.ProjectStatusApproved},
		{"unapproved project maps to awaiting approval", false, controllers.ProjectStatusAwaitingApproval},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := controllers.ProjectStatusCode(tc.projectStatus); got != tc.expected {
				t.Fatalf("ProjectStatusCode(%v) = %d, expected %d", tc.projectStatus, got, tc.expected)
			}
		})
	}
}
