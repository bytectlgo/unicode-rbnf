package rbnf

import "fmt"

// RbnfError RBNF 错误基类
type RbnfError struct {
	Message string
}

func (e *RbnfError) Error() string {
	return e.Message
}

// RulesetNotFoundError 未找到请求的规则集
type RulesetNotFoundError struct {
	RulesetName string
}

func (e *RulesetNotFoundError) Error() string {
	return fmt.Sprintf("ruleset not found: %s", e.RulesetName)
}

// NoRuleForNumberError 没有找到适用于该数字的规则
type NoRuleForNumberError struct {
	Number      float64
	RulesetName string
}

func (e *NoRuleForNumberError) Error() string {
	return fmt.Sprintf("no rule found for number %v in ruleset %s", e.Number, e.RulesetName)
}
