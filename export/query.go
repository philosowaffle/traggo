package export

import (
	"time"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
)

const tagChunkSize = 500

// Load returns the user's time spans in the given profile scope that overlap the wall-clock range.
// Spans are returned whole, ordered by start (oldest first) with their tags attached.
func Load(db *gorm.DB, userID int, profileIDs []int, from, to time.Time) ([]model.TimeSpan, error) {
	var spans []model.TimeSpan
	err := db.
		Where("user_id = ?", userID).
		Where("profile_id IN (?)", profileIDs).
		Where("start_user_time <= ? AND (end_user_time >= ? OR end_user_time IS NULL)", to, from).
		Order("start_utc ASC, id ASC").
		Find(&spans).Error
	if err != nil {
		return nil, err
	}
	if err := attachTags(db, spans); err != nil {
		return nil, err
	}
	return spans, nil
}

// attachTags loads the tags for spans in chunks to stay under SQLite's bound-variable limit.
func attachTags(db *gorm.DB, spans []model.TimeSpan) error {
	if len(spans) == 0 {
		return nil
	}
	tagsBySpan := make(map[int][]model.TimeSpanTag, len(spans))
	for start := 0; start < len(spans); start += tagChunkSize {
		end := start + tagChunkSize
		if end > len(spans) {
			end = len(spans)
		}
		ids := make([]int, 0, end-start)
		for _, span := range spans[start:end] {
			ids = append(ids, span.ID)
		}
		var tags []model.TimeSpanTag
		if err := db.Where("time_span_id IN (?)", ids).Find(&tags).Error; err != nil {
			return err
		}
		for _, tag := range tags {
			tagsBySpan[tag.TimeSpanID] = append(tagsBySpan[tag.TimeSpanID], tag)
		}
	}
	for i := range spans {
		spans[i].Tags = tagsBySpan[spans[i].ID]
	}
	return nil
}
