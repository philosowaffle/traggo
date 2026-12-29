package model

import (
	"database/sql/driver"
	"fmt"
)

// DashboardRange a named range of a dashboard.
type DashboardRange struct {
	ID          int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	Name        string
	DashboardID int `gorm:"type:int REFERENCES dashboards(id) ON DELETE CASCADE"`
	Editable    bool
	From        string
	To          string
}

// Dashboard a dashboard
type Dashboard struct {
	ID          int  `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	UserID      int  `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID   *int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	GlobalScope string
	Name        string
	Entries     []DashboardEntry
	Ranges      []DashboardRange
	Profiles    []DashboardProfile
}

// Dashboard scope values for global dashboards.
const (
	DashboardScopeAll    = "all"
	DashboardScopeChosen = "chosen"
)

// DashboardProfile is one chosen profile of a global dashboard.
type DashboardProfile struct {
	DashboardID int `gorm:"type:int REFERENCES dashboards(id) ON DELETE CASCADE;unique_index:idx_dashboard_profile"`
	ProfileID   int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE;unique_index:idx_dashboard_profile"`
}

// BeforeCreate rejects dashboards with an inconsistent profile/scope combination.
func (d *Dashboard) BeforeCreate() error {
	if d.ProfileID != nil {
		if *d.ProfileID == 0 || d.GlobalScope != "" {
			return errProfileRequired
		}
		return nil
	}
	if d.GlobalScope != DashboardScopeAll && d.GlobalScope != DashboardScopeChosen {
		return errProfileRequired
	}
	return nil
}

// DashboardEntry an entry which represents a diagram in a dashboard.
type DashboardEntry struct {
	ID          int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	DashboardID int `gorm:"type:int REFERENCES dashboards(id) ON DELETE CASCADE"`
	Title       string
	Total       bool `gorm:"default:false"`
	Type        DashboardType
	Keys        string
	Interval    Interval
	RangeID     int
	RangeFrom   string
	RangeTo     string
	TagFilters  []DashboardTagFilter

	MobilePosition  string
	DesktopPosition string
}

// DashboardTagFilter a tag for filtering timespans
type DashboardTagFilter struct {
	DashboardEntryID int `gorm:"type:int REFERENCES dashboard_entries(id) ON DELETE CASCADE"`
	Key              string
	StringValue      string
	Include          bool
}

// DashboardType the dashboard type
type DashboardType string

// Value for db
func (t DashboardType) Value() (driver.Value, error) {
	return string(t), nil
}

// Scan for db
func (t *DashboardType) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		*t = DashboardType(v)
	case string:
		*t = DashboardType(v)
	default:
		return fmt.Errorf("expected string or []byte but was %#v", value)
	}
	return nil
}

// Interval the interval in which the diagram data should be grouped.
type Interval string

// Value for db
func (t Interval) Value() (driver.Value, error) {
	return string(t), nil
}

// Scan for db
func (t *Interval) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		*t = Interval(v)
	case string:
		*t = Interval(v)
	default:
		return fmt.Errorf("expected string or []byte but was %#v", value)
	}
	return nil
}

// No lint errors please.
const (
	TypePieChart        DashboardType = "piechart"
	TypeBarChart        DashboardType = "barchart"
	TypeLineChart       DashboardType = "linechart"
	HorizontalTable     DashboardType = "horizontaltable"
	VerticalTable       DashboardType = "verticaltable"
	TypeStackedBarChart DashboardType = "stackedbarchart"

	IntervalHourly  Interval = "hourly"
	IntervalDaily   Interval = "daily"
	IntervalWeekly  Interval = "weekly"
	IntervalMonthly Interval = "monthly"
	IntervalYearly  Interval = "yearly"
	IntervalSingle  Interval = "single"

	NoRangeIDDefined = -1
)
