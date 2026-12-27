package timespan

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// SuggestTagValue suggests a tag value.
func (r *ResolverForTimeSpan) SuggestTagValue(ctx context.Context, key string, query string) ([]string, error) {
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	var suggestions []model.TimeSpanTag
	find := r.DB.
		Select("DISTINCT time_span_tags.string_value").
		Joins("JOIN time_spans on time_spans.id = time_span_tags.time_span_id").
		Where("time_spans.user_id = ?", auth.GetUser(ctx).ID).
		Where("time_spans.profile_id IN (?)", scope.IDs).
		Where(database.QuoteIdent(r.DB, "time_span_tags.key")+" = ?", key).Where("LOWER(string_value) LIKE LOWER(?)", "%"+query+"%").
		Limit(10).
		Find(&suggestions)
	var result []string
	for _, value := range suggestions {
		result = append(result, value.StringValue)
	}

	return result, find.Error
}
