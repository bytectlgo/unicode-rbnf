package rbnf

import (
	"testing"
)

func TestRussian(t *testing.T) {
	engine, err := ForLanguage("ru")
	if err != nil {
		t.Fatalf("Failed to load Russian engine: %v", err)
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

		// 俄语应该有多种形式（性别/格变化）
		if len(result.TextByRuleset) == 0 {
			t.Errorf("FormatNumber(%v, %v) returned no rulesets", tt.number, tt.purpose)
		}
	}
}
