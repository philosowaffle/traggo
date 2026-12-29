package tag

import (
	"fmt"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

func lowerKeyExpr(db *gorm.DB) string {
	return "LOWER(" + database.QuoteIdent(db, "key") + ")"
}

func findGlobalTag(db *gorm.DB, userID int, key string) (model.TagDefinition, bool, error) {
	def := model.TagDefinition{}
	find := db.Where("user_id = ? AND profile_id IS NULL", userID).
		Where(lowerKeyExpr(db)+" = ?", strings.ToLower(key)).Find(&def)
	if find.RecordNotFound() {
		return def, false, nil
	}
	if find.Error != nil {
		return def, false, find.Error
	}
	return def, true, nil
}

// findTag resolves a tag key in the active scope: the active profile's tag first in a
// single profile, then a global tag. In All profiles only global tags resolve.
func findTag(db *gorm.DB, userID int, scope profile.Scope, key string) (model.TagDefinition, bool, error) {
	if scope.Single != nil {
		def := model.TagDefinition{}
		find := db.Where("user_id = ? AND profile_id = ?", userID, scope.Single.ID).
			Where(lowerKeyExpr(db)+" = ?", strings.ToLower(key)).Find(&def)
		if find.RecordNotFound() {
			global, found, err := findGlobalTag(db, userID, key)
			if err != nil {
				return global, false, err
			}
			if found {
				return global, true, nil
			}
			return model.TagDefinition{}, false, fmt.Errorf("tag with key '%s' does not exist", key)
		}
		if find.Error != nil {
			return def, false, find.Error
		}
		return def, false, nil
	}

	global, found, err := findGlobalTag(db, userID, key)
	if err != nil {
		return global, false, err
	}
	if found {
		return global, true, nil
	}
	if _, err := scope.RequireSingle(); err != nil {
		return model.TagDefinition{}, false, err
	}
	return model.TagDefinition{}, false, fmt.Errorf("tag with key '%s' does not exist", key)
}

func profilesWithKey(db *gorm.DB, userID int, key string) ([]model.Profile, error) {
	var profiles []model.Profile
	sub := db.Model(new(model.TagDefinition)).
		Select("profile_id").
		Where("user_id = ? AND profile_id IS NOT NULL", userID).
		Where(lowerKeyExpr(db)+" = ?", strings.ToLower(key)).
		SubQuery()
	err := db.Where("user_id = ?", userID).
		Where("id IN (?)", sub).
		Order("id asc").
		Find(&profiles).Error
	return profiles, err
}

func profileNames(profiles []model.Profile) []string {
	names := make([]string, 0, len(profiles))
	for _, p := range profiles {
		names = append(names, p.Name)
	}
	return names
}
