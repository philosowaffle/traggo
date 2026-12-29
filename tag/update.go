package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/jinzhu/copier"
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
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	profileID := active.ID

	tag := model.TagDefinition{}
	if r.DB.Where("user_id = ? AND profile_id = ?", userID, profileID).Where(database.QuoteIdent(r.DB, "key")+" = ?", key).Find(&tag).RecordNotFound() {
		return nil, fmt.Errorf("tag with key '%s' does not exist", key)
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

	tx := r.DB.Begin()

	newValue := model.TagDefinition{
		Key:         strings.ToLower(key),
		Color:       color,
		Description: desc,
		UserID:      userID,
		ProfileID:   profileID,
	}

	if newKey != nil && *newKey != key {
		if strings.Contains(*newKey, " ") {
			tx.Rollback()
			return nil, fmt.Errorf("tag must not contain spaces")
		}
		*newKey = strings.ToLower(*newKey)
		newValue.Key = *newKey
		timeSpansIdsOfProfile := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()

		if err := tx.
			Model(new(model.TimeSpanTag)).
			Where("time_span_id in ?", timeSpansIdsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", key).
			Updates(map[string]interface{}{"key": *newKey}).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		quickAddSetIdsOfProfile := tx.Model(new(model.QuickAddTagSet)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()

		if err := tx.
			Model(new(model.QuickAddTagSetTag)).
			Where("quick_add_tag_set_id in ?", quickAddSetIdsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", key).
			Updates(map[string]interface{}{"key": *newKey}).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		usedInEntries, err := entriesUsingTag(tx, userID, profileID, key)
		if err != nil {
			tx.Rollback()
			return nil, err
		}

		for _, entry := range usedInEntries {
			tags := strings.Split(entry.Keys, ",")
			for index, tagInEntry := range tags {
				if tagInEntry == key {
					tags[index] = *newKey
				}
			}
			entry.Keys = strings.Join(tags, ",")
			if err := tx.Save(&entry).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		}
	}

	if err := tx.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id = ?", userID, profileID).Where(database.QuoteIdent(tx, "key")+" = ?", key).Updates(map[string]interface{}{
		"key":         newValue.Key,
		"color":       color,
		"description": desc,
	}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	update := tx.Commit()

	gqlTag := &gqlmodel.TagDefinition{}
	copier.Copy(gqlTag, &newValue)
	return gqlTag, update.Error
}
