package tag

import (
	"sort"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

func toExternal(def model.TagDefinition, overrides map[int]model.TagProfileOverride, activeProfileID *int) *gqlmodel.TagDefinition {
	global := def.ProfileID == nil
	color := def.Color
	hidden := false
	if global && activeProfileID != nil {
		if override, ok := overrides[*activeProfileID]; ok {
			if override.Color != "" {
				color = override.Color
			}
			hidden = override.Hidden
		}
	}

	result := &gqlmodel.TagDefinition{
		Key:         def.Key,
		Color:       color,
		Description: def.Description,
		Usages:      def.Usages,
		ProfileID:   def.ProfileID,
		Global:      global,
		Hidden:      hidden,
		Overrides:   []*gqlmodel.TagProfileOverride{},
	}
	if global {
		globalColor := def.Color
		result.GlobalColor = &globalColor
		ids := make([]int, 0, len(overrides))
		for id := range overrides {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			override := overrides[id]
			item := &gqlmodel.TagProfileOverride{ProfileID: id, Hidden: override.Hidden}
			if override.Color != "" {
				overrideColor := override.Color
				item.Color = &overrideColor
			}
			result.Overrides = append(result.Overrides, item)
		}
	}
	return result
}

func loadOverridesForKey(db *gorm.DB, userID int, key string) (map[int]model.TagProfileOverride, error) {
	result := map[int]model.TagProfileOverride{}
	var rows []model.TagProfileOverride
	err := db.Where("user_id = ?", userID).
		Where(lowerKeyExpr(db)+" = ?", strings.ToLower(key)).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ProfileID] = row
	}
	return result, nil
}

func loadOverridesForKeys(db *gorm.DB, userID int, keys []string) (map[string]map[int]model.TagProfileOverride, error) {
	result := map[string]map[int]model.TagProfileOverride{}
	if len(keys) == 0 {
		return result, nil
	}
	lowerKeys := make([]string, len(keys))
	for i, key := range keys {
		lowerKeys[i] = strings.ToLower(key)
	}
	var rows []model.TagProfileOverride
	err := db.Where("user_id = ?", userID).
		Where(lowerKeyExpr(db)+" IN (?)", lowerKeys).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		key := strings.ToLower(row.Key)
		if result[key] == nil {
			result[key] = map[int]model.TagProfileOverride{}
		}
		result[key][row.ProfileID] = row
	}
	return result, nil
}

func activeProfileID(scope profile.Scope) *int {
	if scope.Single == nil {
		return nil
	}
	id := scope.Single.ID
	return &id
}
