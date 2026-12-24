package controllers_test

import (
	"testing"

	"github.com/kossiitkgp/kwoc-backend/v2/utils"
)

// Simulate a database created before approval_status existed, with one approved
// project. Running MigrateModels must add the column and backfill it to approved.
func TestMigrationBackfillsApprovedProjects(t *testing.T) {
	db := setTestDB()
	defer unsetTestDB(db)

	if err := db.Exec("ALTER TABLE projects DROP COLUMN IF EXISTS approval_status").Error; err != nil {
		t.Fatalf("Could not drop approval_status to simulate an old schema: %v", err)
	}

	name := getTestUsername()
	if err := db.Exec(
		"INSERT INTO projects (name, project_status, created_at, updated_at) VALUES (?, true, NOW(), NOW())",
		name,
	).Error; err != nil {
		t.Fatalf("Could not insert approved project: %v", err)
	}

	var id int
	if err := db.Raw("SELECT id FROM projects WHERE name = ?", name).Scan(&id).Error; err != nil {
		t.Fatalf("Could not read inserted project id: %v", err)
	}

	if err := utils.MigrateModels(db); err != nil {
		t.Fatalf("MigrateModels failed on an old schema: %v", err)
	}

	var status int
	if err := db.Raw("SELECT approval_status FROM projects WHERE id = ?", id).Scan(&status).Error; err != nil {
		t.Fatalf("Could not read approval_status after migration: %v", err)
	}
	if status != utils.ApprovalStatusApproved {
		t.Fatalf("approved project has approval_status %d after migration, expected %d", status, utils.ApprovalStatusApproved)
	}
}
