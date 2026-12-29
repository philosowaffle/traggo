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

// MakeTagGlobal promotes the active profile's tag to a global tag, absorbing same-key
// tags from the user's other profiles. With dryRun true nothing is committed.
func (r *ResolverForTag) MakeTagGlobal(ctx context.Context, key string, dryRun bool) (*gqlmodel.MakeTagGlobalResult, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	lowerKey := strings.ToLower(key)

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.MakeTagGlobalResult, error) {
		tx.Rollback()
		return nil, err
	}

	tag := model.TagDefinition{}
	find := tx.Where("user_id = ? AND profile_id = ?", userID, active.ID).
		Where(lowerKeyExpr(tx)+" = ?", lowerKey).Find(&tag)
	if find.RecordNotFound() {
		return fail(fmt.Errorf("tag with key '%s' does not exist", key))
	}
	if find.Error != nil {
		return fail(find.Error)
	}

	var profiles []model.Profile
	if err := tx.Where("user_id = ?", userID).Find(&profiles).Error; err != nil {
		return fail(err)
	}
	profileNamesByID := make(map[int]string, len(profiles))
	for _, p := range profiles {
		profileNamesByID[p.ID] = p.Name
	}

	var absorbedTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id IS NOT NULL AND profile_id <> ?", userID, active.ID).
		Where(lowerKeyExpr(tx)+" = ?", lowerKey).
		Order("profile_id asc").
		Find(&absorbedTags).Error; err != nil {
		return fail(err)
	}

	if err := tx.Model(new(model.TagDefinition)).
		Where("user_id = ? AND profile_id = ?", userID, active.ID).
		Where(lowerKeyExpr(tx)+" = ?", lowerKey).
		Updates(map[string]interface{}{"profile_id": gorm.Expr("NULL")}).Error; err != nil {
		return fail(err)
	}

	absorbed := make([]*gqlmodel.AbsorbedTag, 0, len(absorbedTags))
	for _, other := range absorbedTags {
		otherProfileID := *other.ProfileID
		var colorOverride *string
		if other.Color != tag.Color {
			c := other.Color
			colorOverride = &c
			var existing model.TagProfileOverride
			overrideFind := tx.Where("profile_id = ?", otherProfileID).
				Where(lowerKeyExpr(tx)+" = ?", lowerKey).
				Find(&existing)
			if overrideFind.Error != nil && !overrideFind.RecordNotFound() {
				return fail(overrideFind.Error)
			}
			if overrideFind.RecordNotFound() {
				override := model.TagProfileOverride{
					UserID:    userID,
					ProfileID: otherProfileID,
					Key:       lowerKey,
					Color:     other.Color,
				}
				if err := tx.Create(&override).Error; err != nil {
					return fail(err)
				}
			} else if err := tx.Model(new(model.TagProfileOverride)).
				Where("profile_id = ?", otherProfileID).
				Where(database.QuoteIdent(tx, "key")+" = ?", existing.Key).
				Updates(map[string]interface{}{"color": other.Color}).Error; err != nil {
				return fail(err)
			}
		}
		absorbed = append(absorbed, &gqlmodel.AbsorbedTag{
			ProfileID:           otherProfileID,
			ProfileName:         profileNamesByID[otherProfileID],
			ColorOverride:       colorOverride,
			DescriptionDiffered: other.Description != tag.Description,
		})
		if err := tx.Where("user_id = ? AND profile_id = ?", userID, otherProfileID).
			Where(lowerKeyExpr(tx)+" = ?", lowerKey).
			Delete(new(model.TagDefinition)).Error; err != nil {
			return fail(err)
		}
	}

	tag.ProfileID = nil
	overrides, err := loadOverridesForKey(tx, userID, tag.Key)
	if err != nil {
		return fail(err)
	}
	activeID := active.ID
	result := &gqlmodel.MakeTagGlobalResult{
		Tag:      toExternal(tag, overrides, &activeID),
		Absorbed: absorbed,
	}

	if dryRun {
		if err := tx.Rollback().Error; err != nil {
			return nil, err
		}
	} else if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return result, nil
}
