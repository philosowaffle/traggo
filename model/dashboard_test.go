package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDashboardTypeScan(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    DashboardType
		wantErr bool
	}{
		{name: "bytes", value: []byte("piechart"), want: TypePieChart},
		{name: "string", value: "piechart", want: TypePieChart},
		{name: "invalid type", value: 42, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got DashboardType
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

func TestIntervalScan(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    Interval
		wantErr bool
	}{
		{name: "bytes", value: []byte("daily"), want: IntervalDaily},
		{name: "string", value: "daily", want: IntervalDaily},
		{name: "invalid type", value: 42, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Interval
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
