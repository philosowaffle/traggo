package model

// TagDefinition describes a tag.
type TagDefinition struct {
	Key          string
	UserID       int  `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID    *int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	Color        string
	Description  string
	Usages       int  `gorm:"-"`
	CreateGlobal bool `gorm:"-"`
}

// IsGlobal reports whether the tag is global to all of the user's profiles.
func (t TagDefinition) IsGlobal() bool {
	return t.ProfileID == nil
}

// BeforeCreate rejects tag definitions without a profile unless they are explicitly global.
func (t *TagDefinition) BeforeCreate() error {
	if t.ProfileID == nil {
		if !t.CreateGlobal {
			return errProfileRequired
		}
		return nil
	}
	if *t.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}
