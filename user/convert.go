package user

import (
	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

func toExternal(u *model.User) *gqlmodel.User {
	result := &gqlmodel.User{}
	copier.Copy(result, u)
	result.LastProfileID = nil
	if u.LastProfileID != 0 {
		id := u.LastProfileID
		result.LastProfileID = &id
	}
	return result
}
