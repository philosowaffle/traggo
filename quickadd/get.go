package quickadd

import (
	"context"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// QuickAddTagSets returns all quick-add items of the signed-in user in creation order.
func (r *ResolverForQuickAdd) QuickAddTagSets(ctx context.Context) ([]*gqlmodel.QuickAddTagSet, error) {
	userID := auth.GetUser(ctx).ID
	sets := []model.QuickAddTagSet{}
	find := r.DB.
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where(&model.QuickAddTagSet{UserID: userID}).
		Order("id asc").
		Find(&sets)
	if find.Error != nil {
		return nil, find.Error
	}
	return toExternals(sets), nil
}
