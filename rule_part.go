package rbnf

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// RulePart 规则部分的接口
type RulePart interface {
	isRulePart()
}

// TextRulePart 字面文本规则部分
type TextRulePart struct {
	Text string
}

func (t *TextRulePart) isRulePart() {}

// SubType 替换类型
type SubType int

const (
	// SubTypeRemainder 使用余数作为规则值
	SubTypeRemainder SubType = iota
	// SubTypeQuotient 使用商作为规则值
	SubTypeQuotient
)

// SubRulePart 替换规则部分
type SubRulePart struct {
	Type          SubType
	IsOptional    bool
	TextBefore    string
	TextAfter     string
	RulesetName   *string // nil 表示使用当前规则集
	FormatPattern *string // DecimalFormat 模式（如 #,##0.00）
}

func (s *SubRulePart) isRulePart() {}

// ReplaceRulePart 替换为其他规则集（保持值不变）
type ReplaceRulePart struct {
	RulesetName string
}

func (r *ReplaceRulePart) isRulePart() {}

// PluralFormatPart 复数格式函数
type PluralFormatPart struct {
	FunctionName  string
	FunctionValue string
	PreviousState *ParseState
	PreviousPart  RulePart
}

func (p *PluralFormatPart) isRulePart() {}

// Render 渲染复数格式
func (p *PluralFormatPart) Render(number float64) string {
	countZero := strings.Count(p.FunctionValue, "0")
	numberStr := fmt.Sprintf("%v", number)

	if countZero > 0 && len(numberStr) > countZero {
		numberStr = numberStr[:len(numberStr)-countZero]
	}

	var value, valueMany int64
	if len(numberStr) > 0 {
		if v, err := strconv.ParseInt(numberStr[len(numberStr)-1:], 10, 64); err == nil {
			value = v
		}
	}
	if len(numberStr) >= 2 {
		if v, err := strconv.ParseInt(numberStr[len(numberStr)-2:], 10, 64); err == nil {
			valueMany = v
		}
	}

	cleanFn := strings.ReplaceAll(strings.ReplaceAll(p.FunctionName, "cardinal,", ""), "ordinal,", "")

	// zero
	if zeroMatch := regexp.MustCompile(`zero\{(.*?)\}`).FindStringSubmatch(cleanFn); len(zeroMatch) > 1 {
		if value == 0 {
			return zeroMatch[1]
		}
	}

	// one
	if oneMatch := regexp.MustCompile(`one\{(.*?)\}`).FindStringSubmatch(cleanFn); len(oneMatch) > 1 {
		if value == 1 {
			return oneMatch[1]
		}
	}

	// two
	if twoMatch := regexp.MustCompile(`two\{(.*?)\}`).FindStringSubmatch(cleanFn); len(twoMatch) > 1 {
		if value == 2 {
			return twoMatch[1]
		}
	}

	// few
	if fewMatch := regexp.MustCompile(`few\{(.*?)\}`).FindStringSubmatch(cleanFn); len(fewMatch) > 1 {
		if value >= 2 && value <= 4 {
			return fewMatch[1]
		}
	}

	// many
	if manyMatch := regexp.MustCompile(`many\{(.*?)\}`).FindStringSubmatch(cleanFn); len(manyMatch) > 1 {
		if valueMany >= 11 && valueMany <= 19 {
			return manyMatch[1]
		}
	}

	// other
	if otherMatch := regexp.MustCompile(`other\{(.*?)\}`).FindStringSubmatch(cleanFn); len(otherMatch) > 1 {
		return otherMatch[1]
	}

	return ""
}

// ParseState 解析器状态
type ParseState int

const (
	ParseStateText ParseState = iota
	ParseStateSubOptionalBefore
	ParseStateSubOptionalAfter
	ParseStateSubPluralFormat
	ParseStateSubRemainder
	ParseStateSubQuotient
	ParseStateSubRulesetName
	ParseStateReplaceRulesetName
)
