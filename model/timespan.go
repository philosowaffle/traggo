package model

import "time"

// TimeSpan is basically a tagged time range.
type TimeSpan struct {
	ID            int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	StartUTC      time.Time
	EndUTC        *time.Time
	StartUserTime time.Time
	EndUserTime   *time.Time
	OffsetUTC     int
	UserID        int `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	ProfileID     int `gorm:"type:int REFERENCES profiles(id) ON DELETE CASCADE"`
	Tags          []TimeSpanTag
	Note          string
}

// StartInOffset returns the span start in its stored user offset.
func (t TimeSpan) StartInOffset() time.Time {
	return t.StartUTC.In(time.FixedZone("unknown", t.OffsetUTC))
}

// EndInOffset returns the span end in its stored user offset, or nil for a running timer.
func (t TimeSpan) EndInOffset() *time.Time {
	if t.EndUTC == nil || t.EndUTC.IsZero() {
		return nil
	}
	end := t.EndUTC.In(time.FixedZone("unknown", t.OffsetUTC))
	return &end
}

// BeforeCreate rejects time spans without a profile.
func (t *TimeSpan) BeforeCreate() error {
	if t.ProfileID == 0 {
		return errProfileRequired
	}
	return nil
}

// TimeSpanTag is a tag for a time range
type TimeSpanTag struct {
	TimeSpanID  int `gorm:"type:int REFERENCES time_spans(id) ON DELETE CASCADE"`
	Key         string
	StringValue string
}
