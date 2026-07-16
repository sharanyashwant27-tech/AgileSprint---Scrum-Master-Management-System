package database

import (
	"fmt"
	"strings"

	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/services"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(driver, databaseURL, sqlitePath string) (*gorm.DB, error) {
	var (
		db  *gorm.DB
		err error
	)

	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)}

	switch strings.ToLower(driver) {
	case "postgres", "postgresql":
		db, err = gorm.Open(postgres.Open(databaseURL), cfg)
	default:
		db, err = gorm.Open(sqlite.Open(sqlitePath), cfg)
	}
	if err != nil {
		return nil, fmt.Errorf("open db (%s): %w", driver, err)
	}

	renameLegacyTables(db)

	if err := db.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.RoleDef{},
		&models.Permission{},
		&models.RolePermission{},
		&models.Organization{},
		&models.OrgMember{},
		&models.Project{},
		&models.ProjectMember{},
		&models.Team{},
		&models.TeamMember{},
		&models.LeaveEntry{},
		&models.Sprint{},
		&models.SprintMember{},
		&models.SprintTask{},
		&models.WorkItem{},
		&models.Epic{},
		&models.Story{},
		&models.TaskRow{},
		&models.Bug{},
		&models.Comment{},
		&models.Attachment{},
		&models.WorkLog{},
		&models.BurndownPoint{},
		&models.DailyStandup{},
		&models.StandupUpdate{},
		&models.SprintReview{},
		&models.SprintRetrospective{},
		&models.RetroItem{},
		&models.Notification{},
		&models.ActivityLog{},
		&models.IntegrationSettings{},
	); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	// Normalize legacy board statuses onto the current workflow.
	_ = db.Model(&models.WorkItem{}).Where("status = ?", models.StatusInReview).
		Update("status", models.StatusCodeReview)
	_ = db.Model(&models.WorkItem{}).Where("status = ?", models.StatusBlocked).
		Update("status", models.StatusInProgress)

	if err := seedRBAC(db); err != nil {
		return nil, fmt.Errorf("seed rbac: %w", err)
	}

	svc := services.New(db)
	svc.BackfillTypedTables()

	return db, nil
}

// renameLegacyTables renames older GORM default names to the canonical schema.
func renameLegacyTables(db *gorm.DB) {
	renames := [][2]string{
		{"daily_standups", "standups"},
		{"sprint_reviews", "reviews"},
		{"sprint_retrospectives", "retrospectives"},
		{"activity_logs", "audit_logs"},
	}
	for _, pair := range renames {
		oldName, newName := pair[0], pair[1]
		if db.Migrator().HasTable(oldName) && !db.Migrator().HasTable(newName) {
			_ = db.Migrator().RenameTable(oldName, newName)
		}
	}
}

func seedRBAC(db *gorm.DB) error {
	roleIDs := map[string]uint{}
	for _, r := range models.DefaultRoles() {
		var existing models.RoleDef
		res := db.Where("code = ?", r.Code).Attrs(models.RoleDef{
			Name: r.Name, Description: r.Description,
		}).FirstOrCreate(&existing, models.RoleDef{Code: r.Code})
		if res.Error != nil {
			return res.Error
		}
		roleIDs[existing.Code] = existing.ID
	}

	permIDs := map[string]uint{}
	for _, p := range models.DefaultPermissions() {
		var existing models.Permission
		res := db.Where("code = ?", p.Code).Attrs(models.Permission{
			Name: p.Name, Description: p.Description,
		}).FirstOrCreate(&existing, models.Permission{Code: p.Code})
		if res.Error != nil {
			return res.Error
		}
		permIDs[existing.Code] = existing.ID
	}

	for roleCode, codes := range models.DefaultRolePermissionCodes() {
		rid, ok := roleIDs[roleCode]
		if !ok {
			continue
		}
		for _, code := range codes {
			pid, ok := permIDs[code]
			if !ok {
				continue
			}
			var link models.RolePermission
			res := db.Where("role_id = ? AND permission_id = ?", rid, pid).
				FirstOrCreate(&link, models.RolePermission{RoleID: rid, PermissionID: pid})
			if res.Error != nil {
				return res.Error
			}
		}
	}
	return nil
}
