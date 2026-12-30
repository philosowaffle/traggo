package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// CopyTagsToProfile copies selected tags from the active profile to another profile of the user.
// Tags whose key already exists in the target profile are skipped and left unchanged.
func (r *ResolverForTag) CopyTagsToProfile(ctx context.Context, toProfileID int, keys []string) (*gqlmodel.CopyTagsResult, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	source, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	if toProfileID == source.ID {
		return nil, fmt.Errorf("cannot copy tags to the same profile")
	}
	target := model.Profile{}
	find := r.DB.Where("id = ? AND user_id = ?", toProfileID, userID).Find(&target)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("profile with id %d does not exist", toProfileID)
	}
	if find.Error != nil {
		return nil, find.Error
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("select at least one tag")
	}

	seen := make(map[string]bool, len(keys))
	sourceTags := make([]model.TagDefinition, 0, len(keys))
	for _, key := range keys {
		lowerKey := strings.ToLower(key)
		if seen[lowerKey] {
			continue
		}
		seen[lowerKey] = true

		def := model.TagDefinition{}
		find := r.DB.Where("user_id = ? AND profile_id = ?", userID, source.ID).
			Where(lowerKeyExpr(r.DB)+" = ?", lowerKey).Find(&def)
		if find.RecordNotFound() {
			if _, found, err := findGlobalTag(r.DB, userID, key); err != nil {
				return nil, err
			} else if found {
				return nil, fmt.Errorf("tag '%s' is global and cannot be copied", key)
			}
			return nil, fmt.Errorf("tag with key '%s' does not exist", key)
		}
		if find.Error != nil {
			return nil, find.Error
		}
		sourceTags = append(sourceTags, def)
	}

	copied := make([]string, 0, len(sourceTags))
	skipped := make([]string, 0, len(sourceTags))
	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.CopyTagsResult, error) {
		tx.Rollback()
		return nil, err
	}
	for _, def := range sourceTags {
		var existing int
		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id = ?", userID, toProfileID).
			Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(def.Key)).
			Count(&existing).Error; err != nil {
			return fail(err)
		}
		if existing > 0 {
			skipped = append(skipped, def.Key)
			continue
		}
		targetProfileID := toProfileID
		created := model.TagDefinition{
			Key:         def.Key,
			UserID:      userID,
			ProfileID:   &targetProfileID,
			Color:       def.Color,
			Description: def.Description,
		}
		if err := tx.Create(&created).Error; err != nil {
			return fail(err)
		}
		copied = append(copied, def.Key)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return &gqlmodel.CopyTagsResult{Copied: copied, Skipped: skipped}, nil
}
