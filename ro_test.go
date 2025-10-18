package rbnf

import (
	"testing"
)

func TestRomanian(t *testing.T) {
	engine, err := ForLanguage("ro")
	if err != nil {
		t.Fatalf("Failed to load Romanian engine: %v", err)
	}

	tests := []struct {
		number   interface{}
		purpose  FormatPurpose
		expected string
	}{
		{-100, PurposeCardinal, "minus o sută"},
		{1, PurposeCardinal, "unu"},
		{7, PurposeCardinal, "şapte"}, // 注意：XML 中使用 ş 而非 ș
		{15, PurposeCardinal, "cincisprezece"},
		{42, PurposeCardinal, "patruzeci şi doi"}, // 注意：XML 中使用 ş 和 ş
		{100, PurposeCardinal, "o sută"},
		{1000, PurposeCardinal, "o mie"},
	}

	for _, tt := range tests {
		result, err := engine.FormatNumber(tt.number, tt.purpose, nil, 0)
		if err != nil {
			t.Errorf("FormatNumber(%v, %v) failed: %v", tt.number, tt.purpose, err)
			continue
		}

		if result.Text != tt.expected {
			t.Errorf("FormatNumber(%v, %v) = %q, want %q", tt.number, tt.purpose, result.Text, tt.expected)
		}
	}
}
