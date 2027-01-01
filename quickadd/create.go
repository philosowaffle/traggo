package quickadd

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// CreateQuickAddTagSet creates a custom quick-add item for the signed-in user.
func (r *ResolverForQuickAdd) CreateQuickAddTagSet(ctx context.Context, name string, tags []*gqlmodel.InputTimeSpanTag) (*gqlmodel.QuickAddTagSet, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	validName, validTags, err := validate(r.DB, userID, active.ID, 0, name, tags)
	if err != nil {
		return nil, err
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	set := model.QuickAddTagSet{
		UserID:    userID,
		ProfileID: active.ID,
		Name:      validName,
	}
	if err := tx.Create(&set).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	for i := range validTags {
		validTags[i].QuickAddTagSetID = set.ID
		if err := tx.Create(&validTags[i]).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	set.Tags = validTags
	return toExternal(set), nil
}
