package quickadd

import (
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

func toExternal(set model.QuickAddTagSet) *gqlmodel.QuickAddTagSet {
	tags := make([]*gqlmodel.TimeSpanTag, 0, len(set.Tags))
	for _, tag := range set.Tags {
		tags = append(tags, &gqlmodel.TimeSpanTag{
			Key:   tag.Key,
			Value: tag.StringValue,
		})
	}
	return &gqlmodel.QuickAddTagSet{
		ID:        set.ID,
		Name:      set.Name,
		Tags:      tags,
		ProfileID: set.ProfileID,
	}
}

func toExternals(sets []model.QuickAddTagSet) []*gqlmodel.QuickAddTagSet {
	result := make([]*gqlmodel.QuickAddTagSet, 0, len(sets))
	for _, set := range sets {
		result = append(result, toExternal(set))
	}
	return result
}
