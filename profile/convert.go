package profile

import (
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

func toExternal(p model.Profile, count int) *gqlmodel.Profile {
	return &gqlmodel.Profile{
		ID:            p.ID,
		Name:          p.Name,
		TimeSpanCount: count,
	}
}
