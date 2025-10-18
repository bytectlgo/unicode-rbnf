package rbnf

import (
	"strconv"
	"strings"
)

// SpecialRuleType 特殊规则类型
type SpecialRuleType int

const (
	// SpecialRuleNegativeNumber 负数规则 (-x)
	SpecialRuleNegativeNumber SpecialRuleType = iota
	// SpecialRuleNotANumber IEEE 754 NaN
	SpecialRuleNotANumber
	// SpecialRuleInfinity 无穷大 (Inf)
	SpecialRuleInfinity
	// SpecialRuleImproperFraction 带小数的规则 (x.x)
	SpecialRuleImproperFraction
)

// RuleValue 规则值（可以是整数或特殊规则类型）
type RuleValue struct {
	IsSpecial   bool
	IntValue    int
	SpecialType SpecialRuleType
}

// Rule RBNF 规则
type Rule struct {
	Value RuleValue
	Parts []RulePart
	Radix int
}

// ParseRule 解析 RBNF 规则
func ParseRule(valueStr, text string, radix int) (*Rule, error) {
	rule := &Rule{
		Radix: radix,
		Parts: []RulePart{},
	}

	// 处理特殊规则
	switch valueStr {
	case "-x":
		rule.Value = RuleValue{IsSpecial: true, SpecialType: SpecialRuleNegativeNumber}
	case "x.x", "x,x":
		rule.Value = RuleValue{IsSpecial: true, SpecialType: SpecialRuleImproperFraction}
	case "NaN":
		rule.Value = RuleValue{IsSpecial: true, SpecialType: SpecialRuleNotANumber}
	case "Inf":
		rule.Value = RuleValue{IsSpecial: true, SpecialType: SpecialRuleInfinity}
	default:
		val, err := strconv.Atoi(valueStr)
		if err != nil {
			// 未识别的特殊规则，返回 nil
			return nil, nil
		}
		rule.Value = RuleValue{IsSpecial: false, IntValue: val}
	}

	// 解析规则文本
	state := ParseStateText
	var part RulePart
	isSubOptional := false
	subTextBefore := ""
	skipNextChar := false

	// 将文本转换为 rune 数组以正确处理 Unicode
	runes := []rune(text)

	for x := 0; x < len(runes); x++ {
		if skipNextChar {
			skipNextChar = false
			continue
		}

		c := runes[x]

		// 规则文本结束
		if c == ';' {
			break
		}

		// 占位符，跳过
		if c == '\'' {
			continue
		}

		var nextC rune
		if x+1 < len(runes) {
			nextC = runes[x+1]
		}

		switch c {
		case '>', '→':
			// 余数替换
			if state == ParseStateText || state == ParseStateSubOptionalBefore {
				state = ParseStateSubRemainder

				// 将前一个文本部分的尾部空格移到这里
				if len(rule.Parts) > 0 {
					if textPart, ok := rule.Parts[len(rule.Parts)-1].(*TextRulePart); ok {
						stripped := strings.TrimRight(textPart.Text, " \t\n\r")
						whitespace := textPart.Text[len(stripped):]
						textPart.Text = stripped
						subTextBefore += whitespace
					}
				}

				part = &SubRulePart{
					Type:       SubTypeRemainder,
					IsOptional: isSubOptional,
					TextBefore: subTextBefore,
				}
				rule.Parts = append(rule.Parts, part)
				subTextBefore = ""

			} else if state == ParseStateSubRemainder || state == ParseStateSubRulesetName {
				if nextC == '>' || nextC == '→' {
					// 三重箭头，忽略最后一个箭头
					skipNextChar = true
				}

				if isSubOptional {
					state = ParseStateSubOptionalAfter
				} else {
					state = ParseStateText
					part = nil
				}
			}

		case '<', '←':
			// 商替换
			if state == ParseStateText || state == ParseStateSubOptionalBefore {
				state = ParseStateSubQuotient
				part = &SubRulePart{
					Type:       SubTypeQuotient,
					IsOptional: isSubOptional,
				}
				rule.Parts = append(rule.Parts, part)

			} else if state == ParseStateSubQuotient || state == ParseStateSubRulesetName {
				if isSubOptional {
					state = ParseStateSubOptionalAfter
				} else {
					state = ParseStateText
					part = nil
				}
			}

		case '%':
			// 规则集名称
			if state == ParseStateSubQuotient || state == ParseStateSubRemainder {
				if subPart, ok := part.(*SubRulePart); ok {
					state = ParseStateSubRulesetName
					emptyStr := ""
					subPart.RulesetName = &emptyStr
				}
			} else if state == ParseStateReplaceRulesetName || state == ParseStateSubRulesetName {
				// 继续
			}

		case '$':
			// 复数格式
			if x+1 < len(runes) && runes[x+1] == '(' {
				previousState := state
				previousPart := part
				state = ParseStateSubPluralFormat
				part = &PluralFormatPart{
					FunctionValue: valueStr,
					PreviousState: &previousState,
					PreviousPart:  previousPart,
				}
			} else if state == ParseStateSubPluralFormat && x > 0 && runes[x-1] == ')' {
				if pluralPart, ok := part.(*PluralFormatPart); ok {
					rule.Parts = append(rule.Parts, part)
					if pluralPart.PreviousState != nil {
						state = *pluralPart.PreviousState
					}
					part = pluralPart.PreviousPart
				}
			}

		case '[':
			// 可选开始
			if state == ParseStateText {
				isSubOptional = true
				state = ParseStateSubOptionalBefore
				subTextBefore = ""
			}

		case ']':
			// 可选结束
			if state == ParseStateSubOptionalAfter {
				isSubOptional = false
				state = ParseStateText
				part = nil
			}

		case '=':
			// 规则集替换
			if state == ParseStateText {
				part = &ReplaceRulePart{}
				rule.Parts = append(rule.Parts, part)
				state = ParseStateReplaceRulesetName
			} else if state == ParseStateReplaceRulesetName {
				part = nil
				state = ParseStateText
			}

		default:
			// 根据状态处理字符
			switch state {
			case ParseStateSubOptionalBefore:
				subTextBefore += string(c)

			case ParseStateSubOptionalAfter:
				if subPart, ok := part.(*SubRulePart); ok {
					subPart.TextAfter += string(c)
				}

			case ParseStateSubPluralFormat:
				if pluralPart, ok := part.(*PluralFormatPart); ok {
					if c != '(' && c != ')' {
						pluralPart.FunctionName += string(c)
					}
				}

			case ParseStateSubRulesetName:
				if subPart, ok := part.(*SubRulePart); ok {
					if subPart.RulesetName != nil {
						*subPart.RulesetName += string(c)
					}
				}

			case ParseStateReplaceRulesetName:
				if replacePart, ok := part.(*ReplaceRulePart); ok {
					replacePart.RulesetName += string(c)
				}

			case ParseStateText:
				if part == nil || !isTextPart(part) {
					part = &TextRulePart{}
					rule.Parts = append(rule.Parts, part)
				}
				if textPart, ok := part.(*TextRulePart); ok {
					textPart.Text += string(c)
				}

			default:
				// 十进制格式模式
				if c == '#' || c == '0' || c == ',' || c == '.' {
					if subPart, ok := part.(*SubRulePart); ok {
						if subPart.FormatPattern == nil {
							emptyStr := ""
							subPart.FormatPattern = &emptyStr
						}
						*subPart.FormatPattern += string(c)
					}
				}
			}
		}
	}

	return rule, nil
}

func isTextPart(part RulePart) bool {
	_, ok := part.(*TextRulePart)
	return ok
}
