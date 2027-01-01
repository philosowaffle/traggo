package timespan

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// Timers returns all running timers for a user
func (r *ResolverForTimeSpan) Timers(ctx context.Context) ([]*gqlmodel.TimeSpan, error) {
	user := auth.GetUser(ctx)

	var timeSpans []model.TimeSpan
	if err := r.DB.Preload("Tags").
		Where("user_id = ?", user.ID).
		Where("end_user_time is null").
		Order("start_user_time DESC").
		Find(&timeSpans).Error; err != nil {
		return nil, err
	}

	result := []*gqlmodel.TimeSpan{}
	for _, span := range timeSpans {
		result = append(result, timeSpanToExternal(span))
	}
	return result, nil
}
