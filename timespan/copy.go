package timespan

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// CopyTimeSpan copies a time span.
func (r *ResolverForTimeSpan) CopyTimeSpan(ctx context.Context, id int, start model.Time, end *model.Time) (*gqlmodel.TimeSpan, error) {
	old := &model.TimeSpan{ID: id}

	find := r.DB.Preload("Tags").Where("user_id = ?", auth.GetUser(ctx).ID).Find(old)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("time span with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	timeSpan, err := timespanToInternal(auth.GetUser(ctx).ID, old.ProfileID, start, end, tagsToInputTag(old.Tags), old.Note)
	if err != nil {
		return nil, err
	}
	if err := TagsExist(r.DB, old.ProfileID, timeSpan.Tags); err != nil {
		return nil, err
	}
	if err := r.DB.Create(&timeSpan).Error; err != nil {
		return nil, err
	}
	return timeSpanToExternal(timeSpan), nil
}
