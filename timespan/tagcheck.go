package timespan

import (
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

// TagsExist rejects unknown tag keys and duplicate tag keys for a profile.
func TagsExist(db *gorm.DB, profileID int, tags []model.TimeSpanTag) error {
	existingTags := make(map[string]struct{})

	for _, tag := range tags {
		if _, ok := existingTags[tag.Key]; ok {
			return fmt.Errorf("tag '%s' is present multiple times", tag.Key)
		}

		if db.Where(database.QuoteIdent(db, "key")+" = ?", tag.Key).Where("profile_id = ?", profileID).Find(new(model.TagDefinition)).RecordNotFound() {
			return fmt.Errorf("tag '%s' does not exist", tag.Key)
		}

		existingTags[tag.Key] = struct{}{}
	}
	return nil
}
