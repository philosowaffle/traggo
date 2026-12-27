package tag

import (
	"context"
	"fmt"

	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// RemoveTag removes a tag.
func (r *ResolverForTag) RemoveTag(ctx context.Context, key string) (*gqlmodel.TagDefinition, error) {
	tag := model.TagDefinition{}
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	profileID := active.ID

	if r.DB.Where("user_id = ? AND profile_id = ?", userID, profileID).Where(database.QuoteIdent(r.DB, "key")+" = ?", key).Find(&tag).RecordNotFound() {
		return nil, fmt.Errorf("tag with key '%s' does not exist", key)
	}

	usedInEntries, err := entriesUsingTag(r.DB, userID, profileID, key)
	if err != nil {
		return nil, err
	}

	if len(usedInEntries) > 0 {
		dashboard := &model.Dashboard{ID: usedInEntries[0].DashboardID}
		r.DB.Find(dashboard)
		return nil, fmt.Errorf("tag '%s' is used in dashboard '%s' entry '%s', remove this reference before deleting the tag", key, dashboard.Name, usedInEntries[0].Title)
	}

	tx := r.DB.Begin()
	if err := tx.Where("user_id = ? AND profile_id = ?", userID, profileID).Where(database.QuoteIdent(tx, "key")+" = ?", key).
		Delete(new(model.TagDefinition)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	timeSpansIdsOfProfile := tx.Model(new(model.TimeSpan)).
		Select("id").
		Where("user_id = ? AND profile_id = ?", userID, profileID).
		SubQuery()

	if err := tx.
		Where("time_span_id in ?", timeSpansIdsOfProfile).
		Where(database.QuoteIdent(tx, "key")+" = ?", key).
		Delete(new(model.TimeSpanTag)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	remove := tx.Commit()
	gqlTag := &gqlmodel.TagDefinition{}
	copier.Copy(gqlTag, &tag)
	return gqlTag, remove.Error
}
