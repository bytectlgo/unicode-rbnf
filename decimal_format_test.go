package rbnf

import (
	"testing"
)

func TestDecimalFormat(t *testing.T) {
	tests := []struct {
		value    interface{}
		pattern  string
		expected string
	}{
		{1234.5, "#,##0.00", "1,234.50"},
		{1234.567, "#,##0.00", "1,234.57"},
		{0.5, "#,##0.00", "0.50"},
		{1234, "#,##0", "1,234"},
		{1234.5, "#,##0", "1,235"},
		{5, "000", "005"},
		{5.3, "0.0", "5.3"},
		{5.36, "0.0", "5.4"},
		// 百分比
		{0.25, "0.00%", "0.25%"},
		{1.5, "0%", "2%"},
	}

	for _, tt := range tests {
		result, err := FormatDecimal(tt.value, tt.pattern)
		if err != nil {
			t.Errorf("FormatDecimal(%v, %q) failed: %v", tt.value, tt.pattern, err)
			continue
		}

		if result != tt.expected {
			t.Errorf("FormatDecimal(%v, %q) = %q, want %q", tt.value, tt.pattern, result, tt.expected)
		}
	}
}

func TestFormatDecimalWithOptions(t *testing.T) {
	tests := []struct {
		value    float64
		opts     DecimalFormatOptions
		expected string
	}{
		{
			value: 1234.56,
			opts: DecimalFormatOptions{
				UseGrouping:       true,
				MinIntegerDigits:  1,
				MinFractionDigits: 2,
				MaxFractionDigits: 2,
			},
			expected: "1,234.56",
		},
		{
			value: 123.4,
			opts: DecimalFormatOptions{
				UseGrouping:       true,
				MinIntegerDigits:  1,
				MinFractionDigits: 2,
				MaxFractionDigits: 2,
				Prefix:            "$",
			},
			expected: "$123.40",
		},
		{
			value: 0.85,
			opts: DecimalFormatOptions{
				UseGrouping:       false,
				MinIntegerDigits:  1,
				MinFractionDigits: 0,
				MaxFractionDigits: 2,
				Suffix:            "%",
			},
			expected: "0.85%",
		},
		{
			value: -1234.56,
			opts: DecimalFormatOptions{
				UseGrouping:       true,
				MinIntegerDigits:  1,
				MinFractionDigits: 2,
				MaxFractionDigits: 2,
				Prefix:            "$",
			},
			expected: "$-1,234.56",
		},
	}

	for _, tt := range tests {
		result := FormatDecimalWithOptions(tt.value, tt.opts)
		if result != tt.expected {
			t.Errorf("FormatDecimalWithOptions(%v, %+v) = %q, want %q",
				tt.value, tt.opts, result, tt.expected)
		}
	}
}
