package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"

	"gorm.io/gorm"
)

// ApproveProject godoc
//
//	@Summary		Approves a project
//	@Description	Approves a project given its ID. The check and the update happen in one conditional statement, so concurrent approvals cannot both succeed.
//	@Accept			plain
//	@Produce		json
//	@Success		200	{object}	map[string]string	"Project approved successfully."
//	@Failure		400	{object}	utils.HTTPMessage	"Project is already approved, or the ID is invalid."
//	@Failure		404	{object}	utils.HTTPMessage	"Project does not exist."
//	@Failure		500	{object}	utils.HTTPMessage	"Error updating project status in the database."
//	@Router			/project/{id}/approve [post]
func ApproveProject(w http.ResponseWriter, r *http.Request) {
	app := r.Context().Value(middleware.APP_CTX_KEY).(*middleware.App)
	db := app.Db.WithContext(r.Context())

	isAdmin := r.Context().Value(middleware.LOGIN_CTX_IS_ADMIN_KEY).(bool)
	if !isAdmin {
		utils.LogWarnAndRespond(r, w, "Error: Unauthorized access. Admins only.", http.StatusUnauthorized)
		return
	}

	reqParams := mux.Vars(r)
	if reqParams["id"] == "" {
		utils.LogWarnAndRespond(r, w, "Error: Project ID not provided in the request URL.", http.StatusBadRequest)
		return
	}

	projectId, err := strconv.Atoi(reqParams["id"])
	if err != nil {
		utils.LogErrAndRespond(r, w, err, "Error parsing project ID.", http.StatusBadRequest)
		return
	}

	// One conditional UPDATE: it only matches a live, unapproved project, so the
	// check and the write are atomic. Two concurrent approvals cannot both succeed.
	res := db.Table("projects").
		Where("id = ? AND project_status = ? AND deleted_at IS NULL", projectId, false).
		Updates(map[string]any{
			"project_status":  true,
			"approval_status": utils.ApprovalStatusApproved,
		})
	if res.Error != nil {
		utils.LogErrAndRespond(r, w, res.Error, "Error updating project status in the database.", http.StatusInternalServerError)
		return
	}

	if res.RowsAffected == 1 {
		utils.RespondWithJson(r, w, map[string]string{"message": "Project approved successfully."})
		return
	}

	// Zero rows matched: the project is missing, soft-deleted, or already approved.
	// Re-read to tell which one, so the response code is accurate.
	var existing models.Project
	tx := db.Table("projects").
		Select("id", "project_status").
		Where("id = ?", projectId).
		First(&existing)

	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		utils.LogWarnAndRespond(r, w, "Error: Project does not exist.", http.StatusNotFound)
		return
	}
	if tx.Error != nil {
		utils.LogErrAndRespond(r, w, tx.Error, "Error fetching project from the database.", http.StatusInternalServerError)
		return
	}

	utils.LogWarnAndRespond(r, w, "Error: Project is already approved.", http.StatusBadRequest)
}
