package quickadd

import (
	"context"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// QuickAddTagSets returns all quick-add items of the signed-in user in creation order.
func (r *ResolverForQuickAdd) QuickAddTagSets(ctx context.Context) ([]*gqlmodel.QuickAddTagSet, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	sets := []model.QuickAddTagSet{}
	find := r.DB.
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where("user_id = ?", userID).
		Where("profile_id IN (?)", scope.IDs).
		Order("id asc").
		Find(&sets)
	if find.Error != nil {
		return nil, find.Error
	}
	return toExternals(sets), nil
}
