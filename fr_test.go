package rbnf

import (
	"testing"
)

func TestFrench(t *testing.T) {
	engine, err := ForLanguage("fr")
	if err != nil {
		t.Fatalf("Failed to load French engine: %v", err)
	}

	tests := []struct {
		number  interface{}
		purpose FormatPurpose
	}{
		{7, PurposeCardinal},
		{15, PurposeCardinal},
		{42, PurposeCardinal},
		{70, PurposeCardinal}, // soixante-dix
		{80, PurposeCardinal}, // quatre-vingts
		{90, PurposeCardinal}, // quatre-vingt-dix
		{100, PurposeCardinal},
		{1000, PurposeCardinal},
		{1234, PurposeCardinal},
		{1, PurposeOrdinal},
		{2, PurposeOrdinal},
		{11, PurposeOrdinal},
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
	}
}
