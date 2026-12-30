package quickadd

import (
	"context"
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UnpinQuickStart removes a pinned quick start and its tags.
// The pin must belong to the signed-in user.
func (r *ResolverForQuickAdd) UnpinQuickStart(ctx context.Context, id int) (*gqlmodel.QuickStartPin, error) {
	userID := auth.GetUser(ctx).ID
	pin := model.QuickStartPin{}
	find := r.DB.
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where("id = ? AND user_id = ?", id, userID).
		Find(&pin)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("pin with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tx.Where(&model.QuickStartPinTag{QuickStartPinID: id}).Delete(new(model.QuickStartPinTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where("id = ? AND user_id = ?", id, userID).Delete(new(model.QuickStartPin)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return toPinExternal(pin), nil
}
