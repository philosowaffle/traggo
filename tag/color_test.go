package tag

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeColor(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "3 digit", in: "#abc", want: "#abc"},
		{name: "3 digit uppercase", in: "#ABC", want: "#abc"},
		{name: "6 digit uppercase", in: "#1A2B3C", want: "#1a2b3c"},
		{name: "trimmed", in: " #fff ", want: "#fff"},
		{name: "empty", in: "", wantErr: true},
		{name: "named color", in: "red", wantErr: true},
		{name: "missing hash", in: "fff", wantErr: true},
		{name: "too short", in: "#12", wantErr: true},
		{name: "4 digit", in: "#1234", wantErr: true},
		{name: "8 digit", in: "#12345678", wantErr: true},
		{name: "non hex", in: "#zzzzzz", wantErr: true},
		{name: "invalid legacy", in: "#xxx", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeColor(tt.in)
			if tt.wantErr {
				require.EqualError(t, err, "tag color must be a hex color like #1a2b3c")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
