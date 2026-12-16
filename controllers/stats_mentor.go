package controllers

import (
	"net/http"

	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"
)

type MentorStats struct {
	Name     string `json:"name"`
	Username string `json:"username"`

	ProjectCount uint `json:"project_count"`
	PullCount    uint `json:"pull_count"`
	CommitCount  uint `json:"commit_count"`
	LinesAdded   uint `json:"lines_added"`
	LinesRemoved uint `json:"lines_removed"`
}

// FetchAllMentorStats godoc
//
//	@Summary		Fetches all Mentor Stats
//	@Description	Fetches the combined stats of the approved projects of every mentor that has at least one approved project. Only projects the mentor owns as the primary mentor are counted. Mentors are ordered by pull count, then commit count, then username.
//	@Accept			plain
//	@Produce		json
//	@Success		200	{object}	[]MentorStats		"Success."
//	@Failure		500	{object}	utils.HTTPMessage	"Error fetching mentor stats from the database."
//
//	@Router			/stats/mentors/ [get]
func FetchAllMentorStats(w http.ResponseWriter, r *http.Request) {
	app := r.Context().Value(middleware.APP_CTX_KEY).(*middleware.App)
	db := app.Db

	// Initialised (not nil) so that an empty result is returned as `[]` and not `null`
	mentor_stats := make([]MentorStats, 0)

	tx := db.
		Table("mentors").
		Select(`mentors.name AS name,
			mentors.username AS username,
			COUNT(projects.id) AS project_count,
			CAST(COALESCE(SUM(projects.pull_count), 0) AS BIGINT) AS pull_count,
			CAST(COALESCE(SUM(projects.commit_count), 0) AS BIGINT) AS commit_count,
			CAST(COALESCE(SUM(projects.lines_added), 0) AS BIGINT) AS lines_added,
			CAST(COALESCE(SUM(projects.lines_removed), 0) AS BIGINT) AS lines_removed`).
		Joins("JOIN projects ON projects.mentor_id = mentors.id AND projects.project_status = ? AND projects.deleted_at IS NULL", true).
		Where("mentors.deleted_at IS NULL").
		Group("mentors.id, mentors.name, mentors.username").
		Order("pull_count DESC, commit_count DESC, mentors.username ASC").
		Scan(&mentor_stats)

	if tx.Error != nil {
		utils.LogErrAndRespond(
			r,
			w,
			tx.Error,
			"Error fetching mentor stats from the database.",
			http.StatusInternalServerError,
		)
		return
	}

	utils.RespondWithJson(r, w, mentor_stats)
}
