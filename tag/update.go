package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateTag updates a tag.
func (r *ResolverForTag) UpdateTag(ctx context.Context, key string, newKey *string, color string, description *string) (*gqlmodel.TagDefinition, error) {
	tag := model.TagDefinition{}
	userID := auth.GetUser(ctx).ID
	if r.DB.Where(&model.TagDefinition{UserID: userID, Key: key}).Find(&tag).RecordNotFound() {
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

	tx := r.DB.Begin()

	newValue := model.TagDefinition{
		Key:         strings.ToLower(key),
		Color:       color,
		Description: desc,
		UserID:      userID,
	}

	if newKey != nil && *newKey != key {
		if strings.Contains(*newKey, " ") {
			tx.Rollback()
			return nil, fmt.Errorf("tag must not contain spaces")
		}
		*newKey = strings.ToLower(*newKey)
		newValue.Key = *newKey
		timeSpansIdsOfUser := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where(&model.TimeSpan{UserID: userID}).
			SubQuery()

		if err := tx.
			Model(new(model.TimeSpanTag)).
			Where("time_span_id in ?", timeSpansIdsOfUser).
			Where(&model.TimeSpanTag{Key: key}).
			Updates(&model.TimeSpanTag{Key: *newKey}).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		quickAddSetIdsOfUser := tx.Model(new(model.QuickAddTagSet)).
			Select("id").
			Where(&model.QuickAddTagSet{UserID: userID}).
			SubQuery()

		if err := tx.
			Model(new(model.QuickAddTagSetTag)).
			Where("quick_add_tag_set_id in ?", quickAddSetIdsOfUser).
			Where(&model.QuickAddTagSetTag{Key: key}).
			Updates(&model.QuickAddTagSetTag{Key: *newKey}).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		usedInEntries, err := entriesUsingTag(tx, userID, key)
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

	if err := tx.Model(new(model.TagDefinition)).Where(&model.TagDefinition{UserID: userID, Key: key}).Updates(map[string]interface{}{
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
