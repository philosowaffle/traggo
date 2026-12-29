package tag

import (
	"context"
	"strings"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// SuggestTag suggests a tag.
func (r *ResolverForTag) SuggestTag(ctx context.Context, query string) ([]*gqlmodel.TagDefinition, error) {
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	userID := auth.GetUser(ctx).ID
	var suggestions []model.TagDefinition
	find := r.DB.Where("user_id = ?", userID).
		Where("(profile_id IN (?) OR profile_id IS NULL)", scope.IDs).
		Where(database.QuoteIdent(r.DB, "key")+" LIKE ?", query+"%").Find(&suggestions)
	if find.Error != nil {
		return nil, find.Error
	}

	globalKeys := []string{}
	for _, tag := range suggestions {
		if tag.ProfileID == nil {
			globalKeys = append(globalKeys, tag.Key)
		}
	}
	overrides, err := loadOverridesForKeys(r.DB, userID, globalKeys)
	if err != nil {
		return nil, err
	}
	active := activeProfileID(scope)
	result := []*gqlmodel.TagDefinition{}
	for _, tag := range suggestions {
		var tagOverrides map[int]model.TagProfileOverride
		if tag.ProfileID == nil {
			tagOverrides = overrides[strings.ToLower(tag.Key)]
			if scope.Single != nil {
				if override, ok := tagOverrides[scope.Single.ID]; ok && override.Hidden {
					continue
				}
			}
		}
		result = append(result, toExternal(tag, tagOverrides, active))
	}
	return result, nil
}
