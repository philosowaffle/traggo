// Package merge moves an existing account's profiles, time spans, tag definitions,
// dashboards and quick-add sets into the profiles of another account in one transaction.
package merge

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

const maxNameLength = 50

// Mapping maps one source profile to a destination profile of the target account.
// Exactly one of TargetProfileID and NewProfileName is set, or neither to use the default plan.
type Mapping struct {
	SourceProfileID int
	TargetProfileID *int
	NewProfileName  *string
}

// Rename records how a colliding name was changed in the destination profile.
type Rename struct {
	From string
	To   string
}

// ProfileSummary is a target account profile as it existed before the merge.
type ProfileSummary struct {
	ID            int
	Name          string
	TimeSpanCount int
}

// ProfileResult describes what happened to one source profile.
type ProfileResult struct {
	SourceProfileID        int
	SourceProfileName      string
	TargetProfileID        *int
	TargetProfileName      string
	NewProfile             bool
	TimeSpans              int
	Tags                   int
	Dashboards             int
	QuickAddTagSets        int
	ConflictingTagKeys     []string
	RenamedDashboards      []Rename
	RenamedQuickAddTagSets []Rename
}

// Result is the summary of a merge. Nothing is returned unless the whole merge succeeded.
type Result struct {
	SourceUsername           string
	TargetUsername           string
	TimeSpans                int
	Tags                     int
	Dashboards               int
	QuickAddTagSets          int
	DevicesRevoked           int
	GlobalTags               int
	GlobalDashboards         int
	ConflictingGlobalTagKeys []string
	RenamedGlobalDashboards  []Rename
	Profiles                 []ProfileResult
	TargetProfiles           []ProfileSummary
}

// Accounts merges the source account into the target account inside tx. The caller owns the
// transaction: commit it for a real merge, roll it back for a preview. Nothing is written to
// the transaction unless validation passes, and every row the merge touches is either moved
// to the target or explicitly deleted.
func Accounts(tx *gorm.DB, sourceID, targetID int, mappings []Mapping) (Result, error) {
	result := Result{
		ConflictingGlobalTagKeys: []string{},
		RenamedGlobalDashboards:  []Rename{},
		Profiles:                 []ProfileResult{},
		TargetProfiles:           []ProfileSummary{},
	}

	source := model.User{}
	find := tx.Where("id = ?", sourceID).Find(&source)
	if find.RecordNotFound() {
		return Result{}, fmt.Errorf("source account does not exist")
	}
	if find.Error != nil {
		return Result{}, find.Error
	}
	target := model.User{}
	find = tx.Where("id = ?", targetID).Find(&target)
	if find.RecordNotFound() {
		return Result{}, fmt.Errorf("target account does not exist")
	}
	if find.Error != nil {
		return Result{}, find.Error
	}
	if sourceID == targetID {
		return Result{}, fmt.Errorf("cannot merge an account into itself")
	}
	result.SourceUsername = source.Name
	result.TargetUsername = target.Name

	if source.Admin && !target.Admin {
		var admins int
		if err := tx.Model(new(model.User)).Where("admin = ?", true).Count(&admins).Error; err != nil {
			return Result{}, err
		}
		if admins <= 1 {
			return Result{}, fmt.Errorf("cannot merge the only administrator account")
		}
	}

	var sourceProfiles []model.Profile
	if err := tx.Where("user_id = ?", sourceID).Order("id asc").Find(&sourceProfiles).Error; err != nil {
		return Result{}, err
	}
	sourceByID := make(map[int]model.Profile, len(sourceProfiles))
	for _, p := range sourceProfiles {
		sourceByID[p.ID] = p
	}

	var targetProfiles []model.Profile
	if err := tx.Where("user_id = ?", targetID).Order("id asc").Find(&targetProfiles).Error; err != nil {
		return Result{}, err
	}
	targetByID := make(map[int]model.Profile, len(targetProfiles))
	takenProfileNames := make(map[string]bool, len(targetProfiles))
	for _, p := range targetProfiles {
		targetByID[p.ID] = p
		takenProfileNames[strings.ToLower(p.Name)] = true
	}

	// Target profile time span counts for the mapping picker, taken before any rows move.
	var counts []struct {
		ProfileID int
		Count     int
	}
	if err := tx.Model(new(model.TimeSpan)).
		Select("profile_id, count(*) as count").
		Where("user_id = ?", targetID).
		Group("profile_id").
		Scan(&counts).Error; err != nil {
		return Result{}, err
	}
	countByProfile := make(map[int]int, len(counts))
	for _, c := range counts {
		countByProfile[c.ProfileID] = c.Count
	}
	for _, p := range targetProfiles {
		result.TargetProfiles = append(result.TargetProfiles, ProfileSummary{
			ID:            p.ID,
			Name:          p.Name,
			TimeSpanCount: countByProfile[p.ID],
		})
	}

	bySource, err := validateMappings(mappings, sourceByID, targetByID)
	if err != nil {
		return Result{}, err
	}

	// Revoke the source's devices and API tokens before moving anything so it cannot start
	// new writes while the merge is running. No device is created for credential checks.
	deviceDelete := tx.Where("user_id = ?", sourceID).Delete(new(model.Device))
	if deviceDelete.Error != nil {
		return Result{}, deviceDelete.Error
	}
	result.DevicesRevoked = int(deviceDelete.RowsAffected)

	destBySource := make(map[int]int, len(sourceProfiles))
	for index, sp := range sourceProfiles {
		mapping, mapped := bySource[sp.ID]

		var dest model.Profile
		newProfile := false
		if mapped && mapping.TargetProfileID != nil {
			dest = targetByID[*mapping.TargetProfileID]
		} else {
			var base string
			switch {
			case mapped && mapping.NewProfileName != nil:
				base = *mapping.NewProfileName
			case index == 0:
				base = source.Name
			default:
				base = source.Name + " - " + sp.Name
			}
			base = truncateRunes(strings.TrimSpace(base), maxNameLength)
			name := uniqueName(base, takenProfileNames, maxNameLength)
			takenProfileNames[strings.ToLower(name)] = true
			dest = model.Profile{UserID: targetID, Name: name}
			if err := tx.Create(&dest).Error; err != nil {
				return Result{}, err
			}
			newProfile = true
		}
		destBySource[sp.ID] = dest.ID

		targetIDCopy := dest.ID
		pr := ProfileResult{
			SourceProfileID:        sp.ID,
			SourceProfileName:      sp.Name,
			TargetProfileID:        &targetIDCopy,
			TargetProfileName:      dest.Name,
			NewProfile:             newProfile,
			ConflictingTagKeys:     []string{},
			RenamedDashboards:      []Rename{},
			RenamedQuickAddTagSets: []Rename{},
		}

		if err := moveTags(tx, sourceID, sp.ID, targetID, dest.ID, &pr); err != nil {
			return Result{}, err
		}

		spanUpdate := tx.Model(new(model.TimeSpan)).
			Where("user_id = ? AND profile_id = ?", sourceID, sp.ID).
			Updates(map[string]interface{}{"user_id": targetID, "profile_id": dest.ID})
		if spanUpdate.Error != nil {
			return Result{}, spanUpdate.Error
		}
		pr.TimeSpans = int(spanUpdate.RowsAffected)

		if err := moveDashboards(tx, sourceID, sp.ID, targetID, dest.ID, &pr); err != nil {
			return Result{}, err
		}
		if err := moveQuickAddTagSets(tx, sourceID, sp.ID, targetID, dest.ID, &pr); err != nil {
			return Result{}, err
		}
		if err := moveQuickStartPins(tx, sourceID, sp.ID, targetID, dest.ID); err != nil {
			return Result{}, err
		}

		result.TimeSpans += pr.TimeSpans
		result.Tags += pr.Tags
		result.Dashboards += pr.Dashboards
		result.QuickAddTagSets += pr.QuickAddTagSets
		result.Profiles = append(result.Profiles, pr)
	}

	if err := moveGlobalTags(tx, sourceID, targetID, destBySource, &result); err != nil {
		return Result{}, err
	}
	if err := moveGlobalDashboards(tx, sourceID, targetID, destBySource, &result); err != nil {
		return Result{}, err
	}
	if err := moveGlobalQuickStartPins(tx, sourceID, targetID); err != nil {
		return Result{}, err
	}

	// A concurrent write could have inserted rows for the source after its profile was moved.
	// Refuse to let the user delete cascade those rows away silently.
	for _, table := range []interface{}{
		new(model.TimeSpan),
		new(model.TagDefinition),
		new(model.Dashboard),
		new(model.QuickAddTagSet),
		new(model.QuickStartPin),
		new(model.TagProfileOverride),
	} {
		var remaining int
		if err := tx.Model(table).Where("user_id = ?", sourceID).Count(&remaining).Error; err != nil {
			return Result{}, err
		}
		if remaining > 0 {
			return Result{}, fmt.Errorf("source account changed during merge, try again")
		}
	}

	// user_settings has no foreign key to users, so it would outlive the source account.
	if err := tx.Where("user_id = ?", sourceID).Delete(new(model.UserSetting)).Error; err != nil {
		return Result{}, err
	}
	if err := tx.Where("user_id = ?", sourceID).Delete(new(model.Profile)).Error; err != nil {
		return Result{}, err
	}
	if err := tx.Where("id = ?", sourceID).Delete(new(model.User)).Error; err != nil {
		return Result{}, err
	}

	return result, nil
}

func validateMappings(mappings []Mapping, sourceByID, targetByID map[int]model.Profile) (map[int]Mapping, error) {
	bySource := make(map[int]Mapping, len(mappings))
	for _, m := range mappings {
		if _, ok := sourceByID[m.SourceProfileID]; !ok {
			return nil, fmt.Errorf("source profile with id %d does not exist", m.SourceProfileID)
		}
		if _, ok := bySource[m.SourceProfileID]; ok {
			return nil, fmt.Errorf("source profile with id %d is mapped more than once", m.SourceProfileID)
		}
		if m.TargetProfileID != nil && m.NewProfileName != nil {
			return nil, fmt.Errorf("source profile with id %d has both a target profile and a new profile name", m.SourceProfileID)
		}
		if m.TargetProfileID != nil {
			if _, ok := targetByID[*m.TargetProfileID]; !ok {
				return nil, fmt.Errorf("target profile with id %d does not exist", *m.TargetProfileID)
			}
		}
		if m.NewProfileName != nil {
			name := strings.TrimSpace(*m.NewProfileName)
			if name == "" {
				return nil, fmt.Errorf("name must not be empty")
			}
			if utf8.RuneCountInString(name) > maxNameLength {
				return nil, fmt.Errorf("name must be at most %d characters", maxNameLength)
			}
			m.NewProfileName = &name
		}
		bySource[m.SourceProfileID] = m
	}
	return bySource, nil
}

func moveTags(tx *gorm.DB, sourceID, sourceProfileID, targetID, destProfileID int, pr *ProfileResult) error {
	var destTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id = ?", targetID, destProfileID).Find(&destTags).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(destTags))
	for _, t := range destTags {
		taken[strings.ToLower(t.Key)] = true
	}
	var targetGlobalTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id IS NULL", targetID).Find(&targetGlobalTags).Error; err != nil {
		return err
	}
	for _, t := range targetGlobalTags {
		taken[strings.ToLower(t.Key)] = true
	}

	var sourceTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).Find(&sourceTags).Error; err != nil {
		return err
	}
	sort.Slice(sourceTags, func(i, j int) bool { return sourceTags[i].Key < sourceTags[j].Key })

	keyColumn := database.QuoteIdent(tx, "key")
	for _, t := range sourceTags {
		lowerKey := strings.ToLower(t.Key)
		whereSource := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).
			Where(keyColumn+" = ?", t.Key)
		if taken[lowerKey] {
			if err := whereSource.Delete(new(model.TagDefinition)).Error; err != nil {
				return err
			}
			if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).
				Where("LOWER("+keyColumn+") = ?", lowerKey).
				Delete(new(model.TagProfileOverride)).Error; err != nil {
				return err
			}
			pr.ConflictingTagKeys = appendUnique(pr.ConflictingTagKeys, t.Key)
			continue
		}
		if err := whereSource.Updates(map[string]interface{}{"user_id": targetID, "profile_id": destProfileID}).Error; err != nil {
			return err
		}
		taken[lowerKey] = true
		pr.Tags++
	}
	return nil
}

func moveDashboards(tx *gorm.DB, sourceID, sourceProfileID, targetID, destProfileID int, pr *ProfileResult) error {
	var destDashboards []model.Dashboard
	if err := tx.Where("user_id = ? AND profile_id = ?", targetID, destProfileID).Find(&destDashboards).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(destDashboards))
	for _, d := range destDashboards {
		taken[strings.ToLower(d.Name)] = true
	}
	var targetGlobalDashboards []model.Dashboard
	if err := tx.Where("user_id = ? AND profile_id IS NULL", targetID).Find(&targetGlobalDashboards).Error; err != nil {
		return err
	}
	for _, d := range targetGlobalDashboards {
		taken[strings.ToLower(d.Name)] = true
	}

	var sourceDashboards []model.Dashboard
	if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).Order("id asc").Find(&sourceDashboards).Error; err != nil {
		return err
	}
	for _, d := range sourceDashboards {
		name := uniqueName(d.Name, taken, maxNameLength)
		taken[strings.ToLower(name)] = true
		if err := tx.Model(new(model.Dashboard)).
			Where("id = ?", d.ID).
			Updates(map[string]interface{}{"user_id": targetID, "profile_id": destProfileID, "name": name}).Error; err != nil {
			return err
		}
		if name != d.Name {
			pr.RenamedDashboards = append(pr.RenamedDashboards, Rename{From: d.Name, To: name})
		}
		pr.Dashboards++
	}
	return nil
}

func moveQuickAddTagSets(tx *gorm.DB, sourceID, sourceProfileID, targetID, destProfileID int, pr *ProfileResult) error {
	var destSets []model.QuickAddTagSet
	if err := tx.Where("user_id = ? AND profile_id = ?", targetID, destProfileID).Find(&destSets).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(destSets))
	for _, s := range destSets {
		taken[strings.ToLower(s.Name)] = true
	}

	var sourceSets []model.QuickAddTagSet
	if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).Order("id asc").Find(&sourceSets).Error; err != nil {
		return err
	}
	for _, s := range sourceSets {
		name := uniqueName(s.Name, taken, maxNameLength)
		taken[strings.ToLower(name)] = true
		if err := tx.Model(new(model.QuickAddTagSet)).
			Where("id = ?", s.ID).
			Updates(map[string]interface{}{"user_id": targetID, "profile_id": destProfileID, "name": name}).Error; err != nil {
			return err
		}
		if name != s.Name {
			pr.RenamedQuickAddTagSets = append(pr.RenamedQuickAddTagSets, Rename{From: s.Name, To: name})
		}
		pr.QuickAddTagSets++
	}
	return nil
}

func moveQuickStartPins(tx *gorm.DB, sourceID, sourceProfileID, targetID, destProfileID int) error {
	var destPins []model.QuickStartPin
	if err := tx.Preload("Tags").
		Where("user_id = ? AND profile_id = ?", targetID, destProfileID).
		Find(&destPins).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(destPins))
	for _, pin := range destPins {
		taken[mergePinSetKey(pin.Tags)] = true
	}
	var sourcePins []model.QuickStartPin
	if err := tx.Preload("Tags").
		Where("user_id = ? AND profile_id = ?", sourceID, sourceProfileID).
		Order("id asc").Find(&sourcePins).Error; err != nil {
		return err
	}
	for _, pin := range sourcePins {
		key := mergePinSetKey(pin.Tags)
		if taken[key] {
			if err := tx.Where("quick_start_pin_id = ?", pin.ID).Delete(new(model.QuickStartPinTag)).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", pin.ID).Delete(new(model.QuickStartPin)).Error; err != nil {
				return err
			}
			continue
		}
		taken[key] = true
		if err := tx.Model(new(model.QuickStartPin)).
			Where("id = ?", pin.ID).
			Updates(map[string]interface{}{"user_id": targetID, "profile_id": destProfileID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func moveGlobalQuickStartPins(tx *gorm.DB, sourceID, targetID int) error {
	var destPins []model.QuickStartPin
	if err := tx.Preload("Tags").
		Where("user_id = ? AND profile_id IS NULL", targetID).
		Find(&destPins).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(destPins))
	for _, pin := range destPins {
		taken[mergePinSetKey(pin.Tags)] = true
	}
	var sourcePins []model.QuickStartPin
	if err := tx.Preload("Tags").
		Where("user_id = ? AND profile_id IS NULL", sourceID).
		Order("id asc").Find(&sourcePins).Error; err != nil {
		return err
	}
	for _, pin := range sourcePins {
		key := mergePinSetKey(pin.Tags)
		if taken[key] {
			if err := tx.Where("quick_start_pin_id = ?", pin.ID).Delete(new(model.QuickStartPinTag)).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", pin.ID).Delete(new(model.QuickStartPin)).Error; err != nil {
				return err
			}
			continue
		}
		taken[key] = true
		if err := tx.Model(new(model.QuickStartPin)).
			Where("id = ?", pin.ID).
			Updates(map[string]interface{}{"user_id": targetID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func mergePinSetKey(tags []model.QuickStartPinTag) string {
	pairs := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, tag := range tags {
		pair := tag.Key + "\x00" + tag.StringValue
		if seen[pair] {
			continue
		}
		seen[pair] = true
		pairs = append(pairs, pair)
	}
	sort.Strings(pairs)
	return strings.Join(pairs, "\x01")
}

func sortedDestSources(destBySource map[int]int) []int {
	ids := make([]int, 0, len(destBySource))
	for id := range destBySource {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

func moveGlobalTags(tx *gorm.DB, sourceID, targetID int, destBySource map[int]int, result *Result) error {
	keyColumn := database.QuoteIdent(tx, "key")
	var sourceTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id IS NULL", sourceID).
		Order(keyColumn + " asc").Find(&sourceTags).Error; err != nil {
		return err
	}
	for _, t := range sourceTags {
		lowerKey := strings.ToLower(t.Key)
		var targetGlobalCount int
		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id IS NULL", targetID).
			Where("LOWER("+keyColumn+") = ?", lowerKey).
			Count(&targetGlobalCount).Error; err != nil {
			return err
		}
		var targetProfileCount int
		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id IS NOT NULL", targetID).
			Where("LOWER("+keyColumn+") = ?", lowerKey).
			Count(&targetProfileCount).Error; err != nil {
			return err
		}
		if targetGlobalCount > 0 || targetProfileCount > 0 {
			if err := tx.Where("user_id = ? AND profile_id IS NULL", sourceID).
				Where("LOWER("+keyColumn+") = ?", lowerKey).
				Delete(new(model.TagDefinition)).Error; err != nil {
				return err
			}
			if err := tx.Where("user_id = ?", sourceID).
				Where("LOWER("+keyColumn+") = ?", lowerKey).
				Delete(new(model.TagProfileOverride)).Error; err != nil {
				return err
			}
			result.ConflictingGlobalTagKeys = appendUnique(result.ConflictingGlobalTagKeys, t.Key)
			if targetGlobalCount == 0 && targetProfileCount > 0 {
				seenDest := map[int]bool{}
				for _, sourceProfileID := range sortedDestSources(destBySource) {
					destID := destBySource[sourceProfileID]
					if seenDest[destID] {
						continue
					}
					seenDest[destID] = true
					var destCount int
					if err := tx.Model(new(model.TagDefinition)).
						Where("user_id = ? AND profile_id = ?", targetID, destID).
						Where("LOWER("+keyColumn+") = ?", lowerKey).
						Count(&destCount).Error; err != nil {
						return err
					}
					if destCount > 0 {
						continue
					}
					destIDCopy := destID
					copied := model.TagDefinition{
						Key:         t.Key,
						UserID:      targetID,
						ProfileID:   &destIDCopy,
						Color:       t.Color,
						Description: t.Description,
					}
					if err := tx.Create(&copied).Error; err != nil {
						return err
					}
				}
			}
			continue
		}

		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id IS NULL", sourceID).
			Where("LOWER("+keyColumn+") = ?", lowerKey).
			Updates(map[string]interface{}{"user_id": targetID}).Error; err != nil {
			return err
		}

		var overrides []model.TagProfileOverride
		if err := tx.Where("user_id = ?", sourceID).
			Where("LOWER("+keyColumn+") = ?", lowerKey).
			Order("profile_id asc").
			Find(&overrides).Error; err != nil {
			return err
		}
		seenDest := map[int]bool{}
		for _, override := range overrides {
			destID, ok := destBySource[override.ProfileID]
			if !ok || seenDest[destID] {
				if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, override.ProfileID).
					Where(keyColumn+" = ?", override.Key).
					Delete(new(model.TagProfileOverride)).Error; err != nil {
					return err
				}
				continue
			}
			seenDest[destID] = true
			var existingCount int
			if err := tx.Model(new(model.TagProfileOverride)).
				Where("user_id = ? AND profile_id = ?", targetID, destID).
				Where("LOWER("+keyColumn+") = ?", lowerKey).
				Count(&existingCount).Error; err != nil {
				return err
			}
			if existingCount > 0 {
				if err := tx.Where("user_id = ? AND profile_id = ?", sourceID, override.ProfileID).
					Where(keyColumn+" = ?", override.Key).
					Delete(new(model.TagProfileOverride)).Error; err != nil {
					return err
				}
				continue
			}
			if err := tx.Model(new(model.TagProfileOverride)).
				Where("user_id = ? AND profile_id = ?", sourceID, override.ProfileID).
				Where(keyColumn+" = ?", override.Key).
				Updates(map[string]interface{}{"user_id": targetID, "profile_id": destID}).Error; err != nil {
				return err
			}
		}
		result.GlobalTags++
		result.Tags++
	}
	return nil
}

func moveGlobalDashboards(tx *gorm.DB, sourceID, targetID int, destBySource map[int]int, result *Result) error {
	var targetDashboards []model.Dashboard
	if err := tx.Where("user_id = ?", targetID).Find(&targetDashboards).Error; err != nil {
		return err
	}
	taken := make(map[string]bool, len(targetDashboards))
	for _, d := range targetDashboards {
		taken[strings.ToLower(d.Name)] = true
	}
	var sourceDashboards []model.Dashboard
	if err := tx.Where("user_id = ? AND profile_id IS NULL", sourceID).
		Order("id asc").Find(&sourceDashboards).Error; err != nil {
		return err
	}
	for _, d := range sourceDashboards {
		name := uniqueName(d.Name, taken, maxNameLength)
		taken[strings.ToLower(name)] = true
		if err := tx.Model(new(model.Dashboard)).
			Where("id = ?", d.ID).
			Updates(map[string]interface{}{"user_id": targetID, "name": name}).Error; err != nil {
			return err
		}
		var scopeRows []model.DashboardProfile
		if err := tx.Where("dashboard_id = ?", d.ID).Order("profile_id asc").Find(&scopeRows).Error; err != nil {
			return err
		}
		if err := tx.Where("dashboard_id = ?", d.ID).Delete(new(model.DashboardProfile)).Error; err != nil {
			return err
		}
		seenDest := map[int]bool{}
		for _, row := range scopeRows {
			destID, ok := destBySource[row.ProfileID]
			if !ok || seenDest[destID] {
				continue
			}
			seenDest[destID] = true
			newRow := model.DashboardProfile{DashboardID: d.ID, ProfileID: destID}
			if err := tx.Create(&newRow).Error; err != nil {
				return err
			}
		}
		if name != d.Name {
			result.RenamedGlobalDashboards = append(result.RenamedGlobalDashboards, Rename{From: d.Name, To: name})
		}
		result.GlobalDashboards++
		result.Dashboards++
	}
	return nil
}

// uniqueName returns base unless taken already contains it (case-insensitively). On collision it
// appends " (2)", " (3)", ... to base truncated by runes to max.
func uniqueName(base string, taken map[string]bool, max int) string {
	if !taken[strings.ToLower(base)] {
		return base
	}
	for n := 2; ; n++ {
		suffix := fmt.Sprintf(" (%d)", n)
		candidate := truncateRunes(base, max-utf8.RuneCountInString(suffix)) + suffix
		if !taken[strings.ToLower(candidate)] {
			return candidate
		}
	}
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
