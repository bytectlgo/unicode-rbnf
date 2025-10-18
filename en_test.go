package rbnf

import (
	"math"
	"testing"
)

func TestEnglish(t *testing.T) {
	engine, err := ForLanguage("en")
	if err != nil {
		t.Fatalf("Failed to load English engine: %v", err)
	}

	tests := []struct {
		number   interface{}
		purpose  FormatPurpose
		expected string
	}{
		// 基数
		{7, PurposeCardinal, "seven"},
		{15, PurposeCardinal, "fifteen"},
		{42, PurposeCardinal, "forty-two"},
		{100, PurposeCardinal, "one hundred"},
		{143, PurposeCardinal, "one hundred forty-three"},
		{1000, PurposeCardinal, "one thousand"},
		{1234, PurposeCardinal, "one thousand two hundred thirty-four"},
		{3144, PurposeCardinal, "three thousand one hundred forty-four"},
		{10000, PurposeCardinal, "ten thousand"},
		{83145, PurposeCardinal, "eighty-three thousand one hundred forty-five"},
		{100000, PurposeCardinal, "one hundred thousand"},
		{683146, PurposeCardinal, "six hundred eighty-three thousand one hundred forty-six"},
		{1000000, PurposeCardinal, "one million"},
		{10000000, PurposeCardinal, "ten million"},
		{100000000, PurposeCardinal, "one hundred million"},
		{1000000000, PurposeCardinal, "one billion"},

		// 特殊规则
		{-1, PurposeCardinal, "minus one"},

		// 分数
		{3.14, PurposeCardinal, "three point one four"},
		{"5.3", PurposeCardinal, "five point three"},
		{0.0123, PurposeCardinal, "zero point zero one two three"},

		// 序数
		{20, PurposeOrdinal, "twentieth"},
		{30, PurposeOrdinal, "thirtieth"},
		{99, PurposeOrdinal, "ninety-ninth"},
		{11, PurposeOrdinal, "eleventh"},

		// 年份
		{1999, PurposeYear, "nineteen ninety-nine"},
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

	// NaN
	result, err := engine.FormatNumber(math.NaN(), PurposeCardinal, nil, 0)
	if err != nil {
		t.Errorf("FormatNumber(NaN) failed: %v", err)
	} else if result.Text != "not a number" {
		t.Errorf("FormatNumber(NaN) = %q, want 'not a number'", result.Text)
	}

	// Infinity
	result, err = engine.FormatNumber(math.Inf(1), PurposeCardinal, nil, 0)
	if err != nil {
		t.Errorf("FormatNumber(Inf) failed: %v", err)
	} else if result.Text != "infinity" {
		t.Errorf("FormatNumber(Inf) = %q, want 'infinity'", result.Text)
	}
}
