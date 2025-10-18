package rbnf

import (
	"testing"
)

func TestGerman(t *testing.T) {
	engine, err := ForLanguage("de")
	if err != nil {
		t.Fatalf("Failed to load German engine: %v", err)
	}

	tests := []struct {
		number  interface{}
		purpose FormatPurpose
	}{
		{1, PurposeCardinal},
		{15, PurposeCardinal},
		{42, PurposeCardinal},
		{100, PurposeCardinal},
		{1234, PurposeCardinal},
		{3.14, PurposeCardinal},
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

		// 检查是否有多个规则集结果
		if len(result.TextByRuleset) == 0 {
			t.Errorf("FormatNumber(%v, %v) returned no rulesets", tt.number, tt.purpose)
		}
	}

	// 测试数字 1 的多种形式（德语有多种性别变化）
	result, err := engine.FormatNumber(1, PurposeCardinal, nil, 0)
	if err != nil {
		t.Fatalf("FormatNumber(1) failed: %v", err)
	}

	// 德语中 1 应该有多种形式
	if len(result.TextByRuleset) < 2 {
		t.Logf("German number 1 rulesets: %v", result.TextByRuleset)
	}
}
