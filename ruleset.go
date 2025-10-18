package rbnf

import (
	"math"
	"sort"
)

const (
	// DefaultTolerance 默认容差
	DefaultTolerance = 1e-8
)

// RuleSet 命名的 RBNF 规则集合
type RuleSet struct {
	Name          string
	NumericRules  map[int]*Rule
	SpecialRules  map[SpecialRuleType]*Rule
	IsPrivate     bool
	sortedNumbers []int // 排序的数字键列表（缓存）
}

// NewRuleSet 创建新的规则集
func NewRuleSet(name string, isPrivate bool) *RuleSet {
	return &RuleSet{
		Name:          name,
		NumericRules:  make(map[int]*Rule),
		SpecialRules:  make(map[SpecialRuleType]*Rule),
		IsPrivate:     isPrivate,
		sortedNumbers: []int{},
	}
}

// Update 更新排序键列表
func (rs *RuleSet) Update() {
	rs.sortedNumbers = make([]int, 0, len(rs.NumericRules))
	for key := range rs.NumericRules {
		rs.sortedNumbers = append(rs.sortedNumbers, key)
	}
	sort.Ints(rs.sortedNumbers)
}

// FindRule 根据数字查找最接近的规则
func (rs *RuleSet) FindRule(number float64, tolerance float64, rulesets map[string]*RuleSet) *Rule {
	// 特殊规则
	if number < 0 {
		return rs.FindSpecialRule(SpecialRuleNegativeNumber, rulesets)
	}

	if math.IsNaN(number) {
		return rs.FindSpecialRule(SpecialRuleNotANumber, rulesets)
	}

	if math.IsInf(number, 0) {
		return rs.FindSpecialRule(SpecialRuleInfinity, rulesets)
	}

	// 检查是否为小数
	if math.Abs(number-math.Round(number)) > DefaultTolerance {
		if rule, ok := rs.SpecialRules[SpecialRuleImproperFraction]; ok {
			return rule
		}
		return nil
	}

	// 数值规则
	numberInt := int(number)

	// 更新排序列表（如果需要）
	if len(rs.sortedNumbers) != len(rs.NumericRules) {
		rs.Update()
	}

	if len(rs.sortedNumbers) == 0 {
		return nil
	}

	// 使用二分查找找到插入位置
	index := sort.SearchInts(rs.sortedNumbers, numberInt)
	numRules := len(rs.sortedNumbers)

	if index >= numRules {
		// 使用最后一个规则
		index = numRules - 1
	} else if index < 0 {
		// 使用第一个规则
		index = 0
	}

	ruleNumber := rs.sortedNumbers[index]
	if numberInt < ruleNumber && index > 0 {
		// 不是精确匹配，使用前一个规则
		index--
		ruleNumber = rs.sortedNumbers[index]
	}

	return rs.NumericRules[ruleNumber]
}

// FindSpecialRule 在此规则集或其 0 规则中查找特殊规则
func (rs *RuleSet) FindSpecialRule(specialType SpecialRuleType, rulesets map[string]*RuleSet) *Rule {
	// 首先在当前规则集中查找
	if rule, ok := rs.SpecialRules[specialType]; ok {
		return rule
	}

	// 如果没有提供规则集映射，无法解析替换规则
	if rulesets == nil {
		return nil
	}

	// 查找默认替换规则
	if zeroRule, ok := rs.NumericRules[0]; ok {
		if len(zeroRule.Parts) > 0 {
			if replacePart, ok := zeroRule.Parts[0].(*ReplaceRulePart); ok {
				if replaceRuleset, ok := rulesets[replacePart.RulesetName]; ok {
					// 尝试在替换规则集中解析特殊规则
					return replaceRuleset.FindSpecialRule(specialType, rulesets)
				}
			}
		}
	}

	return nil
}
