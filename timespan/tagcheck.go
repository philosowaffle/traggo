package timespan

import (
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

// TagsExist rejects unknown tag keys and duplicate key:value pairs for a profile.
func TagsExist(db *gorm.DB, profileID int, tags []model.TimeSpanTag) error {
	seenPairs := make(map[string]struct{})
	knownKeys := make(map[string]struct{})

	for _, tag := range tags {
		pair := tag.Key + "\x00" + tag.StringValue
		if _, ok := seenPairs[pair]; ok {
			return fmt.Errorf("tag '%s:%s' is present multiple times", tag.Key, tag.StringValue)
		}

		if _, ok := knownKeys[tag.Key]; !ok {
			find := db.Where(database.QuoteIdent(db, "key")+" = ?", tag.Key).
				Where("user_id = (SELECT user_id FROM profiles WHERE id = ?)", profileID).
				Where("(profile_id = ? OR profile_id IS NULL)", profileID).
				Find(new(model.TagDefinition))
			if find.RecordNotFound() {
				return fmt.Errorf("tag '%s' does not exist", tag.Key)
			}
			if find.Error != nil {
				return find.Error
			}
			knownKeys[tag.Key] = struct{}{}
		}

		seenPairs[pair] = struct{}{}
	}
	return nil
}
