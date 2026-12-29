package model

// TagProfileOverride is a profile's color override or hide setting for a global tag.
type TagProfileOverride struct {
	UserID    int    `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID int    `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE;unique_index:idx_tag_override"`
	Key       string `gorm:"unique_index:idx_tag_override"`
	Color     string
	Hidden    bool
}

// BeforeCreate rejects overrides without a profile.
func (o *TagProfileOverride) BeforeCreate() error {
	if o.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}
