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

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.Profile, error) {
		tx.Rollback()
		return nil, err
	}

	p := model.Profile{}
	find := tx.Where("id = ? AND user_id = ?", id, userID).Find(&p)
	if find.RecordNotFound() {
		return fail(fmt.Errorf("profile with id %d does not exist", id))
	}
	if find.Error != nil {
		return fail(find.Error)
	}

	var profileCount int
	if err := tx.Model(new(model.Profile)).Where("user_id = ?", userID).Count(&profileCount).Error; err != nil {
		return fail(err)
	}
	if profileCount <= 1 {
		return fail(fmt.Errorf("cannot delete the last profile"))
	}

	count, err := timeSpanCount(tx, id)
	if err != nil {
		return fail(err)
	}
	if count > 0 && !deleteTimeSpans {
		return fail(fmt.Errorf("profile has %d time entries; move or delete them first", count))
	}

	if deleteTimeSpans {
		if err := tx.Where("user_id = ? AND profile_id = ?", userID, id).Delete(new(model.TimeSpan)).Error; err != nil {
			return fail(err)
		}
	}
	// MySQL InnoDB ignores inline REFERENCES clauses, so clean up the new side tables explicitly.
	if err := tx.Where("user_id = ? AND profile_id = ?", userID, id).Delete(new(model.TagProfileOverride)).Error; err != nil {
		return fail(err)
	}
	if err := tx.Where("profile_id = ?", id).Delete(new(model.DashboardProfile)).Error; err != nil {
		return fail(err)
	}
	pinIDs := tx.Model(new(model.QuickStartPin)).
		Select("id").
		Where("user_id = ? AND profile_id = ?", userID, id).
		SubQuery()
	if err := tx.Where("quick_start_pin_id IN (?)", pinIDs).Delete(new(model.QuickStartPinTag)).Error; err != nil {
		return fail(err)
	}
	if err := tx.Where("user_id = ? AND profile_id = ?", userID, id).Delete(new(model.QuickStartPin)).Error; err != nil {
		return fail(err)
	}
	if err := tx.Where("id = ? AND user_id = ?", id, userID).Delete(new(model.Profile)).Error; err != nil {
		return fail(err)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return toExternal(p, count), nil
}
