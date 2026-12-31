package controllers

// Project approval states from issue #169. The database still stores a boolean;
// these constants are the target integer scheme and are not wired in yet.
const (
	ProjectStatusAwaitingApproval = 0
	ProjectStatusApproved         = 1
	ProjectStatusRejected         = -1
)

// ProjectStatusCode maps the current boolean approval flag to the #169 integer scheme.
// Rejection is not stored yet, so every non-approved project is reported as awaiting approval.
func ProjectStatusCode(projectStatus bool) int {
	if projectStatus {
		return ProjectStatusApproved
	}
	return ProjectStatusAwaitingApproval
}
