package rbnf

import (
	"testing"
)

func TestPolish(t *testing.T) {
	engine, err := ForLanguage("pl")
	if err != nil {
		t.Fatalf("Failed to load Polish engine: %v", err)
	}

	tests := []struct {
		number   interface{}
		purpose  FormatPurpose
		expected string
	}{
		{7, PurposeCardinal, "siedem"},
		{15, PurposeCardinal, "piętnaście"},
		{42, PurposeCardinal, "czterdzieści dwa"},
		{100, PurposeCardinal, "sto"},
		{143, PurposeCardinal, "sto czterdzieści trzy"},
		{1000, PurposeCardinal, "tysiąc"},
		{1234, PurposeCardinal, "tysiąc dwieście trzydzieści cztery"},
		{3144, PurposeCardinal, "trzy tysiące sto czterdzieści cztery"},
		{10000, PurposeCardinal, "dziesięć tysięcy"},
		{83145, PurposeCardinal, "osiemdziesiąt trzy tysiące sto czterdzieści pięć"},
		{100000, PurposeCardinal, "sto tysięcy"},
		{683146, PurposeCardinal, "sześćset osiemdziesiąt trzy tysiące sto czterdzieści sześć"},
		{1000000, PurposeCardinal, "milion"},
		{10000000, PurposeCardinal, "dziesięć milionów"},
		{100000000, PurposeCardinal, "sto milionów"},
		{1000000000, PurposeCardinal, "miliard"},
		// 特殊规则
		{-1, PurposeCardinal, "minus jeden"},
		{-14, PurposeCardinal, "minus czternaście"},
		// 年份
		{1999, PurposeYear, "tysiąc dziewięćset dziewięćdziesiąt dziewięć"},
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
