package tag

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

type dashboardFilter int

const (
	dashboardsOfProfile dashboardFilter = iota
	dashboardsVisibleInProfile
	dashboardsOfUser
)

func entriesUsingTag(db *gorm.DB, userID int, profileID int, filter dashboardFilter, key string) ([]model.DashboardEntry, error) {
	usedInEntries := []model.DashboardEntry{}
	quotedKeys := database.QuoteIdent(db, "dashboard_entries.keys")
	query := db.
		Joins("INNER JOIN dashboards ON dashboard_entries.dashboard_id = dashboards.id").
		Where("dashboards.user_id = ?", userID)
	switch filter {
	case dashboardsOfProfile:
		query = query.Where("dashboards.profile_id = ?", profileID)
	case dashboardsVisibleInProfile:
		query = query.Where("(dashboards.profile_id = ? OR dashboards.profile_id IS NULL)", profileID)
	case dashboardsOfUser:
		// Every dashboard of the user, including global dashboards.
	}
	err := query.
		Where(quotedKeys+" LIKE ? OR "+quotedKeys+" LIKE ? OR "+quotedKeys+" LIKE ?", "%"+key, "%"+key+"%", key+"%").
		Find(&usedInEntries).Error
	return usedInEntries, err
}
