package timespan

import (
	"context"
	"fmt"
	"time"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateTimeSpan update a time span
func (r *ResolverForTimeSpan) UpdateTimeSpan(ctx context.Context, id int, start model.Time, end *model.Time, tags []*gqlmodel.InputTimeSpanTag, oldStart *model.Time, note string) (*gqlmodel.TimeSpan, error) {
	oldTimeSpan := model.TimeSpan{ID: id}
	find := r.DB.Where("user_id = ?", auth.GetUser(ctx).ID).Find(&oldTimeSpan)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("time span with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	timeSpan, err := timespanToInternal(auth.GetUser(ctx).ID, oldTimeSpan.ProfileID, start, end, tags, note)
	if err != nil {
		return nil, err
	}

	if err := TagsExist(r.DB, oldTimeSpan.ProfileID, timeSpan.Tags); err != nil {
		return nil, err
	}

	timeSpan.ID = id

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tx.Where("time_span_id = ?", timeSpan.ID).Delete(new(model.TimeSpanTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Save(&timeSpan).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	external := timeSpanToExternal(timeSpan)
	if oldStart == nil {
		location := time.FixedZone("unknown", oldTimeSpan.OffsetUTC)
		old := model.Time(oldTimeSpan.StartUTC.In(location))
		oldStart = &old
	}
	external.OldStart = oldStart
	return external, nil
}
