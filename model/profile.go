package model

// Profile is a partition of a user's time spans, tag definitions, dashboards and quick-add sets.
type Profile struct {
	ID     int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	UserID int `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	Name   string
}
