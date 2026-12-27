package tag

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

func entriesUsingTag(db *gorm.DB, userID int, profileID int, key string) ([]model.DashboardEntry, error) {
	usedInEntries := []model.DashboardEntry{}
	quotedKeys := database.QuoteIdent(db, "dashboard_entries.keys")
	err := db.
		Joins("INNER JOIN dashboards ON dashboard_entries.dashboard_id = dashboards.id").
		Where("dashboards.user_id = ?", userID).
		Where("dashboards.profile_id = ?", profileID).
		Where(quotedKeys+" LIKE ? OR "+quotedKeys+" LIKE ? OR "+quotedKeys+" LIKE ?", "%"+key, "%"+key+"%", key+"%").
		Find(&usedInEntries).Error
	return usedInEntries, err
}
