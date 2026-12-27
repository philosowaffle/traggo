package model

// TagDefinition describes a tag.
type TagDefinition struct {
	Key         string
	UserID      int `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID   int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	Color       string
	Description string
	Usages      int `gorm:"-"`
}

// BeforeCreate rejects tag definitions without a profile.
func (t *TagDefinition) BeforeCreate() error {
	if t.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}
