package quickadd

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// PinQuickStart pins a tag set to the active profile or globally.
func (r *ResolverForQuickAdd) PinQuickStart(ctx context.Context, tags []*gqlmodel.InputTimeSpanTag, global bool) (*gqlmodel.QuickStartPin, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	validTags, err := validateTags(r.DB, active.ID, tags)
	if err != nil {
		return nil, err
	}
	sort.Slice(validTags, func(i, j int) bool {
		if validTags[i].Key == validTags[j].Key {
			return validTags[i].StringValue < validTags[j].StringValue
		}
		return validTags[i].Key < validTags[j].Key
	})

	var existing []model.QuickStartPin
	query := r.DB.Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where("user_id = ?", userID)
	if global {
		query = query.Where("profile_id IS NULL")
	} else {
		query = query.Where("profile_id = ?", active.ID)
	}
	if err := query.Find(&existing).Error; err != nil {
		return nil, err
	}
	key := pinSetKey(validTags)
	for _, pin := range existing {
		if pinSetKey(pinTagsAsTimeSpanTags(pin.Tags)) == key {
			return nil, fmt.Errorf("tag set is already pinned")
		}
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.QuickStartPin, error) {
		tx.Rollback()
		return nil, err
	}
	pin := model.QuickStartPin{UserID: userID}
	if global {
		pin.CreateGlobal = true
	} else {
		profileID := active.ID
		pin.ProfileID = &profileID
	}
	if err := tx.Create(&pin).Error; err != nil {
		return fail(err)
	}
	pinTags := make([]model.QuickStartPinTag, 0, len(validTags))
	for _, tag := range validTags {
		pinTags = append(pinTags, model.QuickStartPinTag{
			QuickStartPinID: pin.ID,
			Key:             tag.Key,
			StringValue:     tag.StringValue,
		})
	}
	for i := range pinTags {
		if err := tx.Create(&pinTags[i]).Error; err != nil {
			return fail(err)
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	pin.Tags = pinTags
	return toPinExternal(pin), nil
}

func pinSetKey(tags []model.TimeSpanTag) string {
	copied := make([]model.TimeSpanTag, len(tags))
	copy(copied, tags)
	sort.Slice(copied, func(i, j int) bool {
		if copied[i].Key == copied[j].Key {
			return copied[i].StringValue < copied[j].StringValue
		}
		return copied[i].Key < copied[j].Key
	})
	seen := make(map[string]bool, len(copied))
	parts := make([]string, 0, len(copied))
	for _, tag := range copied {
		pair := tag.Key + "\x00" + tag.StringValue
		if seen[pair] {
			continue
		}
		seen[pair] = true
		parts = append(parts, pair)
	}
	return strings.Join(parts, "\x01")
}

func pinTagsAsTimeSpanTags(tags []model.QuickStartPinTag) []model.TimeSpanTag {
	result := make([]model.TimeSpanTag, 0, len(tags))
	for _, tag := range tags {
		result = append(result, model.TimeSpanTag{Key: tag.Key, StringValue: tag.StringValue})
	}
	return result
}

func toPinExternal(pin model.QuickStartPin) *gqlmodel.QuickStartPin {
	tags := make([]*gqlmodel.TimeSpanTag, 0, len(pin.Tags))
	for _, tag := range pin.Tags {
		tags = append(tags, &gqlmodel.TimeSpanTag{Key: tag.Key, Value: tag.StringValue})
	}
	return &gqlmodel.QuickStartPin{
		ID:        pin.ID,
		Global:    pin.ProfileID == nil,
		ProfileID: pin.ProfileID,
		Tags:      tags,
	}
}
