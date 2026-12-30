package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// UpdateTag updates a tag.
func (r *ResolverForTag) UpdateTag(ctx context.Context, key string, newKey *string, color string, description *string) (*gqlmodel.TagDefinition, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}

	tag, isGlobal, err := findTag(r.DB, userID, scope, key)
	if err != nil {
		return nil, err
	}

	desc := tag.Description
	if description != nil {
		normalized, err := normalizeDescription(description)
		if err != nil {
			return nil, err
		}
		desc = normalized
	}
	if color != tag.Color {
		normalized, err := normalizeColor(color)
		if err != nil {
			return nil, err
		}
		color = normalized
	}

	oldKey := tag.Key
	newValue := tag
	newValue.Color = color
	newValue.Description = desc

	renameTo := ""
	if newKey != nil {
		candidate := strings.ToLower(*newKey)
		if candidate != strings.ToLower(oldKey) {
			if strings.Contains(*newKey, " ") {
				return nil, fmt.Errorf("tag must not contain spaces")
			}
			renameTo = candidate
			newValue.Key = candidate
		}
	}

	if isGlobal {
		if renameTo != "" {
			if _, found, err := findGlobalTag(r.DB, userID, renameTo); err != nil {
				return nil, err
			} else if found {
				return nil, fmt.Errorf("tag with key '%s' does already exist", renameTo)
			}
			profiles, err := profilesWithKey(r.DB, userID, renameTo)
			if err != nil {
				return nil, err
			}
			if len(profiles) > 0 {
				return nil, fmt.Errorf("tag '%s' already exists in profiles: %s; use Make global instead", renameTo, strings.Join(profileNames(profiles), ", "))
			}
		}

		tx := r.DB.Begin()
		if tx.Error != nil {
			return nil, tx.Error
		}
		fail := func(err error) (*gqlmodel.TagDefinition, error) {
			tx.Rollback()
			return nil, err
		}

		if renameTo != "" {
			timeSpansOfUser := tx.Model(new(model.TimeSpan)).
				Select("id").
				Where("user_id = ?", userID).
				SubQuery()
			if err := tx.Model(new(model.TimeSpanTag)).
				Where("time_span_id in ?", timeSpansOfUser).
				Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
				Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
				return fail(err)
			}

			quickAddSetsOfUser := tx.Model(new(model.QuickAddTagSet)).
				Select("id").
				Where("user_id = ?", userID).
				SubQuery()
			if err := tx.Model(new(model.QuickAddTagSetTag)).
				Where("quick_add_tag_set_id in ?", quickAddSetsOfUser).
				Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
				Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
				return fail(err)
			}

			pinsOfUser := tx.Model(new(model.QuickStartPin)).
				Select("id").
				Where("user_id = ?", userID).
				SubQuery()
			if err := tx.Model(new(model.QuickStartPinTag)).
				Where("quick_start_pin_id in ?", pinsOfUser).
				Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
				Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
				return fail(err)
			}

			usedInEntries, err := entriesUsingTag(tx, userID, 0, dashboardsOfUser, oldKey)
			if err != nil {
				return fail(err)
			}
			if err := renameEntryKeys(tx, usedInEntries, oldKey, renameTo); err != nil {
				return fail(err)
			}

			if err := tx.Model(new(model.TagProfileOverride)).
				Where("user_id = ?", userID).
				Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
				Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
				return fail(err)
			}
		}

		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id IS NULL", userID).
			Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(oldKey)).
			Updates(map[string]interface{}{
				"key":         newValue.Key,
				"color":       color,
				"description": desc,
			}).Error; err != nil {
			return fail(err)
		}
		if err := tx.Commit().Error; err != nil {
			return nil, err
		}

		overrides, err := loadOverridesForKey(r.DB, userID, newValue.Key)
		if err != nil {
			return nil, err
		}
		return toExternal(newValue, overrides, activeProfileID(scope)), nil
	}

	active := scope.Single
	profileID := active.ID
	if renameTo != "" {
		if _, found, err := findGlobalTag(r.DB, userID, renameTo); err != nil {
			return nil, err
		} else if found {
			return nil, fmt.Errorf("tag '%s' already exists as a global tag", renameTo)
		}
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.TagDefinition, error) {
		tx.Rollback()
		return nil, err
	}

	if renameTo != "" {
		timeSpansIdsOfProfile := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()
		if err := tx.Model(new(model.TimeSpanTag)).
			Where("time_span_id in ?", timeSpansIdsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
			Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
			return fail(err)
		}

		quickAddSetIdsOfProfile := tx.Model(new(model.QuickAddTagSet)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()
		if err := tx.Model(new(model.QuickAddTagSetTag)).
			Where("quick_add_tag_set_id in ?", quickAddSetIdsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
			Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
			return fail(err)
		}

		pinsOfProfile := tx.Model(new(model.QuickStartPin)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()
		if err := tx.Model(new(model.QuickStartPinTag)).
			Where("quick_start_pin_id in ?", pinsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", oldKey).
			Updates(map[string]interface{}{"key": renameTo}).Error; err != nil {
			return fail(err)
		}

		usedInEntries, err := entriesUsingTag(tx, userID, profileID, dashboardsOfProfile, oldKey)
		if err != nil {
			return fail(err)
		}
		if err := renameEntryKeys(tx, usedInEntries, oldKey, renameTo); err != nil {
			return fail(err)
		}
	}

	if err := tx.Model(new(model.TagDefinition)).
		Where("user_id = ? AND profile_id = ?", userID, profileID).
		Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(oldKey)).
		Updates(map[string]interface{}{
			"key":         newValue.Key,
			"color":       color,
			"description": desc,
		}).Error; err != nil {
		return fail(err)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	newValue.UserID = userID
	newValue.ProfileID = &profileID
	newValue.Usages = 0
	return toExternal(newValue, nil, &profileID), nil
}

func renameEntryKeys(tx *gorm.DB, entries []model.DashboardEntry, oldKey string, newKey string) error {
	for _, entry := range entries {
		tags := strings.Split(entry.Keys, ",")
		changed := false
		for index, tagInEntry := range tags {
			if tagInEntry == oldKey {
				tags[index] = newKey
				changed = true
			}
		}
		if !changed {
			continue
		}
		entry.Keys = strings.Join(tags, ",")
		if err := tx.Save(&entry).Error; err != nil {
			return err
		}
	}
	return nil
}
