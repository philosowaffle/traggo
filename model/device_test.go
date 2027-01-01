package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test(t *testing.T) {
	dType := DeviceType("abc")
	require.Error(t, dType.Valid(), "unknown type")

	require.Equal(t, TypeShortExpiry.Seconds(), 3600)
	require.Equal(t, TypeLongExpiry.Seconds(), 2592000)
	require.Equal(t, TypeNoExpiry.Seconds(), 31536000)
	value, err := TypeNoExpiry.Value()
	require.NoError(t, err)
	require.Equal(t, value, "NoExpiry")
	require.Nil(t, TypeNoExpiry.Valid())

	var scan DeviceType

	err = scan.Scan([]byte("NoExpiry"))
	require.NoError(t, err)
	require.Equal(t, TypeNoExpiry, scan)
}

func TestDeviceTypeScan(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    DeviceType
		wantErr bool
	}{
		{name: "bytes", value: []byte("NoExpiry"), want: TypeNoExpiry},
		{name: "string", value: "NoExpiry", want: TypeNoExpiry},
		{name: "invalid type", value: 42, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got DeviceType
			err := got.Scan(tt.value)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestDeviceExpired(t *testing.T) {
	now := time.Date(2018, 6, 30, 18, 30, 0, 0, time.UTC)
	past := now.Add(-time.Second)
	future := now.Add(time.Second)

	tests := []struct {
		name      string
		type_     DeviceType
		activeAt  time.Time
		expiresAt *time.Time
		expired   bool
	}{
		{name: "short not expired", type_: TypeShortExpiry, activeAt: now.Add(-time.Hour + time.Second), expired: false},
		{name: "short at boundary", type_: TypeShortExpiry, activeAt: now.Add(-time.Hour), expired: false},
		{name: "short expired", type_: TypeShortExpiry, activeAt: now.Add(-time.Hour - time.Second), expired: true},
		{name: "long not expired", type_: TypeLongExpiry, activeAt: now.Add(-30*24*time.Hour + time.Second), expired: false},
		{name: "long at boundary", type_: TypeLongExpiry, activeAt: now.Add(-30 * 24 * time.Hour), expired: false},
		{name: "long expired", type_: TypeLongExpiry, activeAt: now.Add(-30*24*time.Hour - time.Second), expired: true},
		{name: "no expiry never expires", type_: TypeNoExpiry, activeAt: now.Add(-10 * 365 * 24 * time.Hour), expired: false},
		{name: "absolute future on no expiry", type_: TypeNoExpiry, activeAt: now, expiresAt: &future, expired: false},
		{name: "absolute past on no expiry", type_: TypeNoExpiry, activeAt: now, expiresAt: &past, expired: true},
		{name: "absolute boundary on no expiry", type_: TypeNoExpiry, activeAt: now, expiresAt: &now, expired: true},
		{name: "absolute future on short expiry keeps inactivity rule", type_: TypeShortExpiry, activeAt: now.Add(-2 * time.Hour), expiresAt: &future, expired: true},
		{name: "absolute past on long expiry", type_: TypeLongExpiry, activeAt: now, expiresAt: &past, expired: true},
		{name: "absolute future on long expiry", type_: TypeLongExpiry, activeAt: now, expiresAt: &future, expired: false},
		{name: "absolute nil keeps inactivity rule", type_: TypeShortExpiry, activeAt: now.Add(-2 * time.Hour), expiresAt: nil, expired: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := Device{Type: tt.type_, ActiveAt: tt.activeAt, ExpiresAt: tt.expiresAt}
			require.Equal(t, tt.expired, device.Expired(now))
		})
	}
}
