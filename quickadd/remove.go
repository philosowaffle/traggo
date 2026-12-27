package quickadd

import (
	"context"
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveQuickAddTagSet removes a custom quick-add item and its tags.
// The item must belong to the signed-in user.
func (r *ResolverForQuickAdd) RemoveQuickAddTagSet(ctx context.Context, id int) (*gqlmodel.QuickAddTagSet, error) {
	userID := auth.GetUser(ctx).ID
	set := model.QuickAddTagSet{}
	if r.DB.
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where(&model.QuickAddTagSet{ID: id, UserID: userID}).
		Find(&set).RecordNotFound() {
		return nil, fmt.Errorf("quick-add item with id %d does not exist", id)
	}

	tx := r.DB.Begin()
	if err := tx.Where(&model.QuickAddTagSetTag{QuickAddTagSetID: id}).Delete(new(model.QuickAddTagSetTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where(&model.QuickAddTagSet{ID: id, UserID: userID}).Delete(new(model.QuickAddTagSet)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return toExternal(set), nil
}
