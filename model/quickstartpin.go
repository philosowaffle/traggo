package model

import (
	"sort"
	"strings"
)

// QuickStartPin is a pinned quick-start tag set, either for one profile or global (profile_id IS NULL).
type QuickStartPin struct {
	ID           int  `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	UserID       int  `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID    *int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	Tags         []QuickStartPinTag
	CreateGlobal bool `gorm:"-"`
}

// IsGlobal reports whether the pin applies to all of the user's profiles.
func (p QuickStartPin) IsGlobal() bool {
	return p.ProfileID == nil
}

// BeforeCreate rejects pins without a profile unless they are explicitly global.
func (p *QuickStartPin) BeforeCreate() error {
	if p.ProfileID == nil {
		if !p.CreateGlobal {
			return errProfileRequired
		}
		return nil
	}
	if *p.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}

// QuickStartPinTag is one key:value of a QuickStartPin. Key has no FK on purpose (stale pins survive tag deletion).
type QuickStartPinTag struct {
	ID              int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	QuickStartPinID int `gorm:"type:int REFERENCES quick_start_pins(id) ON DELETE CASCADE"`
	Key             string
	StringValue     string
}

// PinSetKey returns the canonical key for a pin's tag set: sorted, deduplicated key/value pairs.
func PinSetKey(tags []QuickStartPinTag) string {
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
