package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// SetTagProfileOverride sets or clears a profile's color override and hide setting for a global tag.
func (r *ResolverForTag) SetTagProfileOverride(ctx context.Context, key string, color *string, hidden bool) (*gqlmodel.TagDefinition, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	global, found, err := findGlobalTag(r.DB, userID, key)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("tag with key '%s' does not exist as a global tag", key)
	}
	if color != nil {
		normalized, err := normalizeColor(*color)
		if err != nil {
			return nil, err
		}
		color = &normalized
	}

	lowerKey := strings.ToLower(global.Key)
	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.TagDefinition, error) {
		tx.Rollback()
		return nil, err
	}

	var existing model.TagProfileOverride
	find := tx.Where("profile_id = ?", active.ID).
		Where(lowerKeyExpr(tx)+" = ?", lowerKey).
		Find(&existing)
	if find.Error != nil && !find.RecordNotFound() {
		return fail(find.Error)
	}
	if color == nil && !hidden {
		if !find.RecordNotFound() {
			if err := tx.Where("profile_id = ?", active.ID).
				Where(database.QuoteIdent(tx, "key")+" = ?", existing.Key).
				Delete(new(model.TagProfileOverride)).Error; err != nil {
				return fail(err)
			}
		}
	} else {
		overrideColor := ""
		if color != nil {
			overrideColor = *color
		}
		if find.RecordNotFound() {
			override := model.TagProfileOverride{
				UserID:    userID,
				ProfileID: active.ID,
				Key:       lowerKey,
				Color:     overrideColor,
				Hidden:    hidden,
			}
			if err := tx.Create(&override).Error; err != nil {
				return fail(err)
			}
		} else {
			if err := tx.Model(new(model.TagProfileOverride)).
				Where("profile_id = ?", active.ID).
				Where(database.QuoteIdent(tx, "key")+" = ?", existing.Key).
				Updates(map[string]interface{}{"color": overrideColor, "hidden": hidden}).Error; err != nil {
				return fail(err)
			}
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	overrides, err := loadOverridesForKey(r.DB, userID, lowerKey)
	if err != nil {
		return nil, err
	}
	profileID := active.ID
	return toExternal(global, overrides, &profileID), nil
}
