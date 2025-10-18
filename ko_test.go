package rbnf

import (
	"testing"
)

func TestKorean(t *testing.T) {
	engine, err := ForLanguage("ko")
	if err != nil {
		t.Fatalf("Failed to load Korean engine: %v", err)
	}

	tests := []struct {
		number  interface{}
		purpose FormatPurpose
	}{
		{1, PurposeCardinal},
		{7, PurposeCardinal},
		{15, PurposeCardinal},
		{42, PurposeCardinal},
		{100, PurposeCardinal},
		{1000, PurposeCardinal},
		{1234, PurposeCardinal},
		{10000, PurposeCardinal},
	}

	for _, tt := range tests {
		result, err := engine.FormatNumber(tt.number, tt.purpose, nil, 0)
		if err != nil {
			t.Errorf("FormatNumber(%v, %v) failed: %v", tt.number, tt.purpose, err)
			continue
		}

		if result.Text == "" {
			t.Errorf("FormatNumber(%v, %v) returned empty text", tt.number, tt.purpose)
		}

		// 韩语有多种计数系统
		if tt.purpose == PurposeCardinal && len(result.TextByRuleset) < 2 {
			t.Logf("Korean number %v rulesets: %v", tt.number, result.TextByRuleset)
		}
	}
}
