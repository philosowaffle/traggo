package timespan

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveTimeSpan removes a timespan.
func (r *ResolverForTimeSpan) RemoveTimeSpan(ctx context.Context, id int) (*gqlmodel.TimeSpan, error) {
	timeSpan := model.TimeSpan{ID: id}
	find := r.DB.Preload("Tags").Where("user_id = ?", auth.GetUser(ctx).ID).Find(&timeSpan)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("timespan with id %d does not exist", timeSpan.ID)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	remove := r.DB.Where(&model.TimeSpan{ID: id}).Delete(new(model.TimeSpan))

	external := timeSpanToExternal(timeSpan)
	return external, remove.Error
}
