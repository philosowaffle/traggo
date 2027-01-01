package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

// Device represents something which can connect to traggo
type Device struct {
	ID int `gorm:"primary_key;unique_index;AUTO_INCREMENT"`
	// Token stores the SHA-256 hash of the raw device token; the raw token is only returned at creation/login.
	Token     string `gorm:"unique"`
	Name      string
	UserID    int `gorm:"type:int REFERENCES users(id) ON DELETE CASCADE"`
	CreatedAt time.Time
	Type      DeviceType
	ActiveAt  time.Time
	// ExpiresAt is an optional absolute expiry time. Nil means no absolute expiry; inactivity expiry still applies.
	ExpiresAt *time.Time
}

// DeviceType the device type
type DeviceType string

// Value for db
func (t DeviceType) Value() (driver.Value, error) {
	return string(t), nil
}

// Scan for db
func (t *DeviceType) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		*t = DeviceType(v)
	case string:
		*t = DeviceType(v)
	default:
		return fmt.Errorf("expected string or []byte but was %#v", value)
	}
	return nil
}

// Seconds returns the amount of seconds after the device expires.
func (t DeviceType) Seconds() int {
	switch t {
	case TypeLongExpiry:
		return 60 * 60 * 24 * 30
	case TypeShortExpiry:
		return 60 * 60
	case TypeNoExpiry:
		return 60 * 60 * 24 * 365
	default:
		return 0
	}
}

// Expired reports whether the device has expired at the given time. A device expires when either its
// absolute ExpiresAt has passed or its inactivity expiry has elapsed (NoExpiry never expires by inactivity).
func (d Device) Expired(now time.Time) bool {
	if d.ExpiresAt != nil && !now.Before(*d.ExpiresAt) {
		return true
	}
	if d.Type == TypeNoExpiry {
		return false
	}
	return d.ActiveAt.Before(now.Add(-time.Duration(d.Type.Seconds()) * time.Second))
}

// Valid checks if the device type is valid.
func (t DeviceType) Valid() error {
	switch t {
	case TypeNoExpiry, TypeShortExpiry, TypeLongExpiry:
		return nil
	default:
		return errors.New("unknown device type")
	}
}

// Device types
const (
	TypeShortExpiry DeviceType = "ShortExpiry"
	TypeLongExpiry  DeviceType = "LongExpiry"
	TypeNoExpiry    DeviceType = "NoExpiry"
)
