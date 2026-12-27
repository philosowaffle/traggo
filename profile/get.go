package profile

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// Profiles returns all profiles of the signed-in user with their time span counts.
func (r *ResolverForProfile) Profiles(ctx context.Context) ([]*gqlmodel.Profile, error) {
	user := auth.GetUser(ctx)
	var profiles []model.Profile
	if err := r.DB.Where("user_id = ?", user.ID).Order("id asc").Find(&profiles).Error; err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		p, err := oldestOrCreate(r.DB, user.ID)
		if err != nil {
			return nil, err
		}
		profiles = []model.Profile{p}
	}
	var counts []struct {
		ProfileID int
		Count     int
	}
	if err := r.DB.Model(new(model.TimeSpan)).
		Select("profile_id, count(*) as count").
		Where("user_id = ?", user.ID).
		Group("profile_id").
		Scan(&counts).Error; err != nil {
		return nil, err
	}
	byProfile := make(map[int]int, len(counts))
	for _, c := range counts {
		byProfile[c.ProfileID] = c.Count
	}
	result := make([]*gqlmodel.Profile, 0, len(profiles))
	for _, p := range profiles {
		result = append(result, toExternal(p, byProfile[p.ID]))
	}
	return result, nil
}
