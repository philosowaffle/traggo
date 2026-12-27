package quickadd

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateQuickAddTagSet updates the name and tags of a custom quick-add item.
// The item must belong to the signed-in user.
func (r *ResolverForQuickAdd) UpdateQuickAddTagSet(ctx context.Context, id int, name string, tags []*gqlmodel.InputTimeSpanTag) (*gqlmodel.QuickAddTagSet, error) {
	userID := auth.GetUser(ctx).ID
	set := model.QuickAddTagSet{}
	if r.DB.Where(&model.QuickAddTagSet{ID: id, UserID: userID}).Find(&set).RecordNotFound() {
		return nil, fmt.Errorf("quick-add item with id %d does not exist", id)
	}

	validName, validTags, err := validate(r.DB, userID, id, name, tags)
	if err != nil {
		return nil, err
	}

	tx := r.DB.Begin()
	if err := tx.Model(new(model.QuickAddTagSet)).Where(&model.QuickAddTagSet{ID: id, UserID: userID}).Update("name", validName).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where(&model.QuickAddTagSetTag{QuickAddTagSetID: id}).Delete(new(model.QuickAddTagSetTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	for i := range validTags {
		validTags[i].QuickAddTagSetID = id
		if err := tx.Create(&validTags[i]).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	set.Name = validName
	set.Tags = validTags
	return toExternal(set), nil
}
