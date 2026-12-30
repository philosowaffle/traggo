package quickadd

import (
	"context"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// QuickStartPins returns the signed-in user's pinned quick starts in creation order.
func (r *ResolverForQuickAdd) QuickStartPins(ctx context.Context) ([]*gqlmodel.QuickStartPin, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	pins := []model.QuickStartPin{}
	find := r.DB.
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where("user_id = ?", userID).
		Where("profile_id IN (?) OR profile_id IS NULL", scope.IDs).
		Order("id asc").
		Find(&pins)
	if find.Error != nil {
		return nil, find.Error
	}
	result := make([]*gqlmodel.QuickStartPin, 0, len(pins))
	for _, pin := range pins {
		result = append(result, toPinExternal(pin))
	}
	return result, nil
}
