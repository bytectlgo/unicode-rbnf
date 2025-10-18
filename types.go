package rbnf

// FormatPurpose 表示数字格式化的目的
type FormatPurpose int

const (
	// PurposeUnknown 未知目的
	PurposeUnknown FormatPurpose = iota
	// PurposeCardinal 基数（如 one, two, three）
	PurposeCardinal
	// PurposeOrdinal 序数（如 first, second, third）
	PurposeOrdinal
	// PurposeYear 年份（如 nineteen ninety-nine）
	PurposeYear
)

// FromRulesetName 从规则集名称确定格式化目的
func (p FormatPurpose) FromRulesetName(rulesetName string) FormatPurpose {
	if len(rulesetName) < 8 || rulesetName[:8] != "spellout" {
		return PurposeUnknown
	}

	switch {
	case contains(rulesetName, "ordinal"):
		return PurposeOrdinal
	case contains(rulesetName, "year"):
		return PurposeYear
	case contains(rulesetName, "cardinal") || contains(rulesetName, "numbering"):
		return PurposeCardinal
	}

	return PurposeUnknown
}

// FormatOptions 格式化选项标志位
type FormatOptions int

const (
	// PreserveSoftHyphens 保留软连字符
	PreserveSoftHyphens FormatOptions = 1 << iota
)

// FormatResult 格式化结果
type FormatResult struct {
	// Text 使用最短规则集名称格式化的文本
	Text string
	// TextRuleset 用于生成 Text 的规则集名称
	TextRuleset string
	// TextByRuleset 每个规则集的格式化文本
	TextByRuleset map[string]string
}

// 辅助函数：检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
