package rbnf

import (
	"testing"
)

func TestSpanish(t *testing.T) {
	engine, err := ForLanguage("es")
	if err != nil {
		t.Fatalf("Failed to load Spanish engine: %v", err)
	}

	tests := []struct {
		number  interface{}
		purpose FormatPurpose
	}{
		{7, PurposeCardinal},
		{15, PurposeCardinal},
		{42, PurposeCardinal},
		{100, PurposeCardinal},
		{1000, PurposeCardinal},
		{1234, PurposeCardinal},
		{3.14, PurposeCardinal},
		{11, PurposeOrdinal},
		{20, PurposeOrdinal},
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
