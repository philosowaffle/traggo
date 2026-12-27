package model

// QuickAddTagSet is a user-defined quick-add item.
type QuickAddTagSet struct {
	ID        int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	UserID    int `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	Name      string
	Tags      []QuickAddTagSetTag
}

// BeforeCreate rejects quick-add items without a profile.
func (q *QuickAddTagSet) BeforeCreate() error {
	if q.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}

// QuickAddTagSetTag is one key:value of a QuickAddTagSet. Key has no FK on purpose (stale items survive tag deletion).
type QuickAddTagSetTag struct {
	ID               int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	QuickAddTagSetID int `gorm:"type:int REFERENCES quick_add_tag_sets(id) ON DELETE CASCADE"`
	Key              string
	StringValue      string
}
