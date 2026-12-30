package quickadd

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/timespan"
)

const maxNameLength = 50

func validate(db *gorm.DB, userID int, profileID int, excludeID int, name string, tags []*gqlmodel.InputTimeSpanTag) (string, []model.QuickAddTagSetTag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil, fmt.Errorf("name must not be empty")
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", nil, fmt.Errorf("name must be at most %d characters", maxNameLength)
	}

	var existing []model.QuickAddTagSet
	if err := db.Where("user_id = ?", userID).Where("profile_id = ?", profileID).Find(&existing).Error; err != nil {
		return "", nil, err
	}
	for _, set := range existing {
		if set.ID == excludeID {
			continue
		}
		if strings.EqualFold(set.Name, name) {
			return "", nil, fmt.Errorf("quick-add item '%s' already exists", name)
		}
	}

	validTags, err := validateTags(db, profileID, tags)
	if err != nil {
		return "", nil, err
	}
	result := make([]model.QuickAddTagSetTag, 0, len(validTags))
	for _, tag := range validTags {
		result = append(result, model.QuickAddTagSetTag{Key: tag.Key, StringValue: tag.StringValue})
	}
	return name, result, nil
}

// validateTags validates a tag list and returns the trimmed key/value pairs.
func validateTags(db *gorm.DB, profileID int, tags []*gqlmodel.InputTimeSpanTag) ([]model.TimeSpanTag, error) {
	if len(tags) == 0 {
		return nil, fmt.Errorf("at least one tag is required")
	}

	result := make([]model.TimeSpanTag, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			return nil, fmt.Errorf("tag must not be empty")
		}
		value := strings.TrimSpace(tag.Value)
		if value == "" || strings.ContainsAny(value, " \t\r\n:") {
			return nil, fmt.Errorf("tag '%s' has an invalid value", tag.Key)
		}
		result = append(result, model.TimeSpanTag{Key: tag.Key, StringValue: value})
	}
	if err := timespan.TagsExist(db, profileID, result); err != nil {
		return nil, err
	}
	return result, nil
}
