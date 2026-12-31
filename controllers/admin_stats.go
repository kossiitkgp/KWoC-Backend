package controllers

import (
	"fmt"
	"net/http"

	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"

	"gorm.io/gorm"
)

// AdminStats are aggregate counts shown on the admin dashboard.
type AdminStats struct {
	RegisteredStudents int64 `json:"registered_students"`
	RegisteredMentors  int64 `json:"registered_mentors"`
	BlogSubmissions    int64 `json:"blog_submissions"`
	PassedMidEvals     int64 `json:"passed_mid_evals"`
	PassedEndEvals     int64 `json:"passed_end_evals"`
	// Students who have not passed end evals yet. This includes both failed and pending students.
	NotPassedEndEvals int64 `json:"not_passed_end_evals"`
}

// countRows counts non-deleted rows in table that match cond.
// Pass "TRUE" as cond to count every row.
func countRows(db *gorm.DB, table string, cond string, args ...any) (int64, error) {
	var count int64
	tx := db.
		Table(table).
		Where("deleted_at IS NULL").
		Where(cond, args...).
		Count(&count)
	if tx.Error != nil {
		return 0, fmt.Errorf("counting %s: %w", table, tx.Error)
	}
	return count, nil
}

// CountAdminStats computes the admin statistics from the database.
func CountAdminStats(db *gorm.DB) (AdminStats, error) {
	var stats AdminStats
	var err error

	if stats.RegisteredStudents, err = countRows(db, "students", "TRUE"); err != nil {
		return AdminStats{}, err
	}
	if stats.RegisteredMentors, err = countRows(db, "mentors", "TRUE"); err != nil {
		return AdminStats{}, err
	}
	if stats.BlogSubmissions, err = countRows(db, "students", "blog_link <> ?", ""); err != nil {
		return AdminStats{}, err
	}
	if stats.PassedMidEvals, err = countRows(db, "students", "passed_mid_evals = ?", true); err != nil {
		return AdminStats{}, err
	}
	if stats.PassedEndEvals, err = countRows(db, "students", "passed_end_evals = ?", true); err != nil {
		return AdminStats{}, err
	}
	if stats.NotPassedEndEvals, err = countRows(db, "students", "passed_end_evals = ?", false); err != nil {
		return AdminStats{}, err
	}

	return stats, nil
}

// FetchAdminStats godoc
//
//	@Summary		Fetches admin statistics
//	@Description	Returns aggregate registration and evaluation counts. Admin only.
//	@Accept			plain
//	@Produce		json
//	@Success		200	{object}	AdminStats			"Admin statistics fetched successfully."
//	@Failure		403	{object}	utils.HTTPMessage	"Admin access required."
//	@Failure		500	{object}	utils.HTTPMessage	"Error fetching admin statistics."
//	@Security		JWT
//	@Router			/admin/stats/ [get]
func FetchAdminStats(w http.ResponseWriter, r *http.Request) {
	isAdmin, ok := r.Context().Value(middleware.LOGIN_CTX_IS_ADMIN_KEY).(bool)
	if !ok || !isAdmin {
		utils.LogWarnAndRespond(r, w, "Admin access required.", http.StatusForbidden)
		return
	}

	app := r.Context().Value(middleware.APP_CTX_KEY).(*middleware.App)

	stats, err := CountAdminStats(app.Db)
	if err != nil {
		utils.LogErrAndRespond(r, w, err, "Error fetching admin statistics.", http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(r, w, stats)
}
