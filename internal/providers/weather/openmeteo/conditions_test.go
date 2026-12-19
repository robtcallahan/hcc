package openmeteo

import (
	"testing"

	"github.com/robtcallahan/hcc/internal/providers/weather"
)

func TestNormalizeCondition(t *testing.T) {
	//- Missing code.
	//- Clear sky (0).
	//- Another recognized code.
	//- An unrecognized code.
	clearSky := weather.ConditionClearSky
	thunderstorm := weather.ConditionThunderstorm
	zero := 0
	ninetyFive := 95
	nineNineNine := 999

	tests := []struct {
		name    string
		code    *int
		want    *weather.Condition
		wantErr bool
	}{
		{
			name:    "Missing code",
			code:    nil,
			want:    nil,
			wantErr: false,
		}, {
			name:    "Clear sky (0)",
			code:    &zero,
			want:    &clearSky,
			wantErr: false,
		}, {
			name:    "Thunderstorm (95)",
			code:    &ninetyFive,
			want:    &thunderstorm,
			wantErr: false,
		}, {
			name:    "Unrecognized code",
			code:    &nineNineNine,
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeCondition(tt.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("normalizeCondition() error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && tt.wantErr {
				t.Errorf("normalizeCondition() error = nil, wantErr %v", tt.wantErr)
			}
			if got == nil && tt.want != nil {
				t.Errorf("normalizeCondition() got = %v, want %v", got, tt.want)
			}
			if got != nil && *got != *tt.want {
				t.Errorf("normalizeCondition() got = %v, want %v", got, tt.want)
			}
		})
	}
}
