package tag

import (
	"context"

	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// SuggestTag suggests a tag.
func (r *ResolverForTag) SuggestTag(ctx context.Context, query string) ([]*gqlmodel.TagDefinition, error) {
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	var suggestions []model.TagDefinition
	find := r.DB.Where("user_id = ?", auth.GetUser(ctx).ID).
		Where("profile_id IN (?)", scope.IDs).
		Where(database.QuoteIdent(r.DB, "key")+" LIKE ?", query+"%").Find(&suggestions)
	var result []*gqlmodel.TagDefinition
	copier.Copy(&result, &suggestions)
	return result, find.Error
}
