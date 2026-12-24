package model

import (
	"testing"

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
