package user

import (
	"github.com/jinzhu/copier"
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// ToExternal converts a model user to its GraphQL form, dropping a lastProfileId that no longer belongs to the user.
func ToExternal(db *gorm.DB, u *model.User) (*gqlmodel.User, error) {
	result := &gqlmodel.User{}
	copier.Copy(result, u)
	result.LastProfileID = nil
	if u.LastProfileID != 0 {
		var count int
		if err := db.Model(new(model.Profile)).
			Where("id = ? AND user_id = ?", u.LastProfileID, u.ID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			id := u.LastProfileID
			result.LastProfileID = &id
		}
	}
	return result, nil
}
