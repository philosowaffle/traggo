package database

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
)

// EnsureDefaultProfile returns the user's oldest profile, creating a "Default" profile
// when the user has none yet.
func EnsureDefaultProfile(db *gorm.DB, userID int) (model.Profile, error) {
	profile := model.Profile{}
	err := db.Where("user_id = ?", userID).Order("id asc").First(&profile).Error
	if err == nil {
		return profile, nil
	}
	if !gorm.IsRecordNotFoundError(err) {
		return profile, err
	}
	profile = model.Profile{UserID: userID, Name: "Default"}
	if err := db.Create(&profile).Error; err != nil {
		return profile, err
	}
	return profile, nil
}

// migrateProfiles creates a "Default" profile for every user without one and assigns
// any unowned profile data to that user's oldest profile. It is idempotent.
func migrateProfiles(db *gorm.DB) error {
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	fail := func(err error) error {
		tx.Rollback()
		return err
	}

	var users []model.User
	if err := tx.Find(&users).Error; err != nil {
		return fail(err)
	}
	for _, user := range users {
		var count int
		if err := tx.Model(new(model.Profile)).Where("user_id = ?", user.ID).Count(&count).Error; err != nil {
			return fail(err)
		}
		if count == 0 {
			if err := tx.Create(&model.Profile{UserID: user.ID, Name: "Default"}).Error; err != nil {
				return fail(err)
			}
		}
	}

	for _, table := range []string{"time_spans", "tag_definitions", "dashboards", "quick_add_tag_sets"} {
		if !tx.HasTable(table) {
			continue
		}
		query := "UPDATE " + table + " SET profile_id = (SELECT MIN(p.id) FROM profiles p WHERE p.user_id = " + table + ".user_id) WHERE profile_id IS NULL OR profile_id = 0"
		if err := tx.Exec(query).Error; err != nil {
			return fail(err)
		}
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}
