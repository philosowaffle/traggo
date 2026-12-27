package profile

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveProfile deletes a profile. It refuses to delete the last profile and, unless
// deleteTimeSpans is true, any profile that still has time spans.
func (r *ResolverForProfile) RemoveProfile(ctx context.Context, id int, deleteTimeSpans bool) (*gqlmodel.Profile, error) {
	userID := auth.GetUser(ctx).ID
	p := model.Profile{}
	find := r.DB.Where("id = ? AND user_id = ?", id, userID).Find(&p)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("profile with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	var profileCount int
	if err := r.DB.Model(new(model.Profile)).Where("user_id = ?", userID).Count(&profileCount).Error; err != nil {
		return nil, err
	}
	if profileCount <= 1 {
		return nil, fmt.Errorf("cannot delete the last profile")
	}

	count, err := timeSpanCount(r.DB, id)
	if err != nil {
		return nil, err
	}
	if count > 0 && !deleteTimeSpans {
		return nil, fmt.Errorf("profile has %d time entries; move or delete them first", count)
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if deleteTimeSpans {
		if err := tx.Where("user_id = ? AND profile_id = ?", userID, id).Delete(new(model.TimeSpan)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Where("id = ? AND user_id = ?", id, userID).Delete(new(model.Profile)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return toExternal(p, count), nil
}
