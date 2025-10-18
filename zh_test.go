package rbnf

import (
	"testing"
)

func TestChinese(t *testing.T) {
	engine, err := ForLanguage("zh")
	if err != nil {
		t.Fatalf("Failed to load Chinese engine: %v", err)
	}

	tests := []struct {
		number   interface{}
		purpose  FormatPurpose
		contains string // 检查结果是否包含特定字符
	}{
		{1, PurposeCardinal, "一"},
		{10, PurposeCardinal, "十"},
		{100, PurposeCardinal, "百"},
		{1000, PurposeCardinal, "千"},
		{10000, PurposeCardinal, "万"},
		{1234, PurposeCardinal, "千"},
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

		if tt.contains != "" && !contains(result.Text, tt.contains) {
			t.Errorf("FormatNumber(%v, %v) = %q, expected to contain %q",
				tt.number, tt.purpose, result.Text, tt.contains)
		}
	}
}
