package controllers

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/kossiitkgp/kwoc-backend/v2/middleware"
	"github.com/kossiitkgp/kwoc-backend/v2/models"
	"github.com/kossiitkgp/kwoc-backend/v2/utils"

	"gorm.io/gorm"
)

const (
	shareHomeURL    = "https://kwoc.kossiitkgp.org/"
	shareBackendURL = "https://kwoc-backend.fly.dev"
)

// html/template escapes every value, so names from GitHub can't inject markup.
var sharePageTemplate = template.Must(template.New("share").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{{.Title}}</title>
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.URL}}">
<meta property="og:type" content="profile">
<meta property="og:site_name" content="KWoC">
<meta name="twitter:card" content="summary">
<meta http-equiv="refresh" content="0; url={{.Home}}">
</head>
<body>
<p><a href="{{.Home}}">Continue to KWoC</a></p>
</body>
</html>`))

type sharePageData struct {
	Title       string
	Description string
	URL         string
	Home        string
}

// ShareStudentPage godoc
//
//	@Summary		Student share page
//	@Description	Returns HTML with Open Graph tags describing a student's KWoC contributions, for link previews.
//	@Produce		html
//	@Param			username	path		string	true	"Student username"
//	@Success		200			{string}	string	"HTML page"
//	@Failure		404			{object}	utils.HTTPMessage	"Student does not exist."
//	@Failure		500			{object}	utils.HTTPMessage	"Database error."
//	@Router			/share/{username} [get]
func ShareStudentPage(w http.ResponseWriter, r *http.Request) {
	app := r.Context().Value(middleware.APP_CTX_KEY).(*middleware.App)
	db := app.Db
	username := mux.Vars(r)["username"]

	var modelStudent models.Student
	tx := db.
		Table("students").
		Where("username = ?", username).
		First(&modelStudent)

	if tx.Error == gorm.ErrRecordNotFound {
		utils.LogWarnAndRespond(
			r,
			w,
			fmt.Sprintf("Student `%s` does not exist.", username),
			http.StatusNotFound,
		)
		return
	}
	if tx.Error != nil {
		utils.LogErrAndRespond(r, w, tx.Error, "Database error.", http.StatusInternalServerError)
		return
	}

	dash := CreateStudentDashboard(modelStudent, db)

	displayName := dash.Name
	if displayName == "" {
		displayName = dash.Username
	}

	data := sharePageData{
		Title: fmt.Sprintf("%s (@%s) on KWoC", displayName, dash.Username),
		Description: fmt.Sprintf(
			"%d merged PRs and %d commits contributed through Kharagpur Winter of Code.",
			dash.PullCount,
			dash.CommitCount,
		),
		URL:  fmt.Sprintf("%s/share/%s", shareBackendURL, dash.Username),
		Home: shareHomeURL,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := sharePageTemplate.Execute(w, data); err != nil {
		utils.LogErr(r, err, "Error rendering share page.")
	}
}
