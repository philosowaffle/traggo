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

// CreateTag creates a tag.
func (r *ResolverForTag) CreateTag(ctx context.Context, key string, color string, description *string, global *bool) (*gqlmodel.TagDefinition, error) {
	if strings.TrimSpace(key) == "" {
		return nil, fmt.Errorf("tag must not be empty")
	}
	if strings.Contains(key, " ") {
		return nil, fmt.Errorf("tag must not contain spaces")
	}

	desc, err := normalizeDescription(description)
	if err != nil {
		return nil, err
	}
	color, err = normalizeColor(color)
	if err != nil {
		return nil, err
	}

	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	lowerKey := strings.ToLower(key)
	createGlobal := global != nil && *global

	definition := &model.TagDefinition{
		Key:         lowerKey,
		Color:       color,
		Description: desc,
		UserID:      userID,
	}

	if createGlobal {
		_, found, err := findGlobalTag(r.DB, userID, lowerKey)
		if err != nil {
			return nil, err
		}
		if found {
			return nil, fmt.Errorf("tag with key '%s' does already exist", lowerKey)
		}
		profiles, err := profilesWithKey(r.DB, userID, lowerKey)
		if err != nil {
			return nil, err
		}
		if len(profiles) > 0 {
			return nil, fmt.Errorf("tag '%s' already exists in profiles: %s; use Make global instead", lowerKey, strings.Join(profileNames(profiles), ", "))
		}
		definition.CreateGlobal = true
	} else {
		active, err := scope.RequireSingle()
		if err != nil {
			return nil, err
		}
		profileID := active.ID
		definition.ProfileID = &profileID

		find := r.DB.Where("user_id = ? AND profile_id = ?", userID, active.ID).
			Where(lowerKeyExpr(r.DB)+" = ?", lowerKey).
			Find(new(model.TagDefinition))
		if find.Error == nil {
			return nil, fmt.Errorf("tag with key '%s' does already exist", lowerKey)
		}
		if !find.RecordNotFound() {
			return nil, find.Error
		}
		_, found, err := findGlobalTag(r.DB, userID, lowerKey)
		if err != nil {
			return nil, err
		}
		if found {
			return nil, fmt.Errorf("tag '%s' already exists as a global tag", lowerKey)
		}
	}

	create := r.DB.Create(&definition)
	if create.Error != nil {
		return nil, create.Error
	}
	return toExternal(*definition, nil, activeProfileID(scope)), nil
}
