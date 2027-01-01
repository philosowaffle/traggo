package timespan

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// StopTimeSpan sets an end date to an existing time span.
func (r *ResolverForTimeSpan) StopTimeSpan(ctx context.Context, id int, end model.Time) (*gqlmodel.TimeSpan, error) {
	old := &model.TimeSpan{ID: id}

	find := r.DB.Preload("Tags").Where("user_id = ?", auth.GetUser(ctx).ID).Find(old)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("time span with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	if old.EndUTC != nil {
		return nil, fmt.Errorf("timespan with id %d has already an end date", id)
	}

	old.SetEnd(end.Time())
	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tx.Where("time_span_id = ?", old.ID).Delete(new(model.TimeSpanTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Save(old).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	external := timeSpanToExternal(*old)
	return external, nil
}
