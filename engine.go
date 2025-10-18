package rbnf

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Engine RBNF 格式化引擎
type Engine struct {
	Language string
	Rulesets map[string]*RuleSet
}

// NewEngine 创建新的引擎
func NewEngine(language string) *Engine {
	return &Engine{
		Language: language,
		Rulesets: make(map[string]*RuleSet),
	}
}

// AddRule 手动添加规则到引擎
func (e *Engine) AddRule(valueStr, ruleText, rulesetName string, radix int, isPrivate bool) *Rule {
	if rulesetName == "" {
		return nil
	}

	ruleset, ok := e.Rulesets[rulesetName]
	if !ok {
		ruleset = NewRuleSet(rulesetName, isPrivate)
		e.Rulesets[rulesetName] = ruleset
	}

	rule, err := ParseRule(valueStr, ruleText, radix)
	if err != nil || rule == nil {
		return nil
	}

	if rule.Value.IsSpecial {
		ruleset.SpecialRules[rule.Value.SpecialType] = rule
	} else {
		ruleset.NumericRules[rule.Value.IntValue] = rule
	}

	return rule
}

// FormatNumber 使用加载的规则集格式化数字
func (e *Engine) FormatNumber(number interface{}, purpose FormatPurpose, rulesetNames []string, options FormatOptions) (FormatResult, error) {
	// 转换数字为 float64
	var num float64
	switch v := number.(type) {
	case int:
		num = float64(v)
	case int64:
		num = float64(v)
	case float64:
		num = v
	case float32:
		num = float64(v)
	case string:
		var err error
		num, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return FormatResult{}, fmt.Errorf("invalid number string: %w", err)
		}
	default:
		return FormatResult{}, fmt.Errorf("unsupported number type: %T", number)
	}

	// 如果没有指定规则集，收集所有符合目的的规则集
	if len(rulesetNames) == 0 {
		for name, ruleset := range e.Rulesets {
			if !ruleset.IsPrivate {
				fp := FormatPurpose(0)
				rulePurpose := fp.FromRulesetName(name)
				if rulePurpose == purpose && !contains(name, "verbose") {
					rulesetNames = append(rulesetNames, name)
				}
			}
		}
	}

	if len(rulesetNames) == 0 {
		return FormatResult{}, fmt.Errorf("no rulesets available")
	}

	// 格式化数字使用每个规则集
	numberStrs := make(map[string]string)
	for _, rulesetName := range rulesetNames {
		result, err := e.formatNumberWithRuleset(num, rulesetName, DefaultTolerance)
		if err != nil {
			// 跳过失败的规则集
			continue
		}

		// 移除软连字符（如果未设置保留选项）
		if options&PreserveSoftHyphens == 0 {
			result = strings.ReplaceAll(result, "\u00ad", "")
		}

		numberStrs[rulesetName] = result
	}

	if len(numberStrs) == 0 {
		return FormatResult{}, &NoRuleForNumberError{Number: num}
	}

	// 选择默认规则集
	defaultRuleset := getDefaultRuleset(e.Language, purpose)
	if _, ok := numberStrs[defaultRuleset]; !ok {
		defaultRuleset = "spellout-numbering"
	}
	if _, ok := numberStrs[defaultRuleset]; !ok {
		// 使用规则集名称最短的
		minLen := -1
		for name := range numberStrs {
			if minLen == -1 || len(name) < minLen {
				minLen = len(name)
				defaultRuleset = name
			}
		}
	}

	return FormatResult{
		Text:          numberStrs[defaultRuleset],
		TextRuleset:   defaultRuleset,
		TextByRuleset: numberStrs,
	}, nil
}

// formatNumberWithRuleset 使用指定规则集格式化数字
func (e *Engine) formatNumberWithRuleset(number float64, rulesetName string, tolerance float64) (string, error) {
	ruleset, ok := e.Rulesets[rulesetName]
	if !ok {
		return "", &RulesetNotFoundError{RulesetName: rulesetName}
	}

	rule := ruleset.FindRule(number, tolerance, e.Rulesets)
	if rule == nil {
		return "", &NoRuleForNumberError{Number: number, RulesetName: rulesetName}
	}

	// 使用对象池获取 string builder
	builder := getStringBuilder()
	defer putStringBuilder(builder)

	var q, r int
	var rDigits string

	// 计算商和余数
	if rule.Value.IsSpecial {
		switch rule.Value.SpecialType {
		case SpecialRuleNegativeNumber:
			r = int(-number)
		case SpecialRuleImproperFraction:
			// 分割整数和小数部分
			parts := strings.Split(fmt.Sprintf("%.10f", number), ".")
			if len(parts) == 2 {
				q, _ = strconv.Atoi(parts[0])
				rDigits = strings.TrimRight(parts[1], "0")
			}
		case SpecialRuleNotANumber, SpecialRuleInfinity:
			// 只需要文本替换
		}
	} else if rule.Value.IntValue > 0 {
		ruleValue := rule.Value.IntValue

		// 调整规则值
		ruleValueStr := strconv.Itoa(ruleValue)
		if len(ruleValueStr) > 1 && ruleValueStr[0] != '1' {
			ruleValue, _ = strconv.Atoi("1" + ruleValueStr[1:])
		}

		// 计算除数
		powerBelow := math.Pow(float64(rule.Radix), math.Floor(math.Log(float64(ruleValue))/math.Log(float64(rule.Radix))))
		powerAbove := math.Pow(float64(rule.Radix), math.Ceil(math.Log(float64(ruleValue))/math.Log(float64(rule.Radix))))

		var divisor float64
		if number >= powerAbove {
			divisor = powerAbove
		} else {
			divisor = powerBelow
		}

		q = int(number / divisor)
		r = int(number) % int(divisor)
	}

	// 处理规则部分
	for _, part := range rule.Parts {
		switch p := part.(type) {
		case *TextRulePart:
			if p.Text != "" {
				builder.WriteString(p.Text)
			}

		case *PluralFormatPart:
			if p.FunctionName != "" {
				builder.WriteString(p.Render(number))
			}

		case *SubRulePart:
			if p.Type == SubTypeQuotient {
				// 商替换
				if q == 0 && (p.IsOptional || p.RulesetName == nil) && rDigits == "" {
					continue
				}

				if p.TextBefore != "" {
					builder.WriteString(p.TextBefore)
				}

				targetRuleset := rulesetName
				if p.RulesetName != nil {
					targetRuleset = *p.RulesetName
				}

				result, err := e.formatNumberWithRuleset(float64(q), targetRuleset, tolerance)
				if err != nil {
					return "", err
				}
				builder.WriteString(result)

				if p.TextAfter != "" {
					builder.WriteString(p.TextAfter)
				}

			} else if p.Type == SubTypeRemainder {
				// 余数替换
				if r == 0 && (p.IsOptional || p.RulesetName == nil) && rDigits == "" {
					continue
				}

				targetRuleset := rulesetName
				if p.RulesetName != nil {
					targetRuleset = *p.RulesetName
				}

				// 如果有小数位，逐位渲染
				if rDigits != "" {
					for _, digitChar := range rDigits {
						digit := int(digitChar - '0')

						if p.TextBefore != "" {
							builder.WriteString(p.TextBefore)
						}

						result, err := e.formatNumberWithRuleset(float64(digit), targetRuleset, tolerance)
						if err != nil {
							return "", err
						}
						builder.WriteString(result)

						if p.TextAfter != "" {
							builder.WriteString(p.TextAfter)
						}
					}
				} else {
					if p.TextBefore != "" {
						builder.WriteString(p.TextBefore)
					}

					result, err := e.formatNumberWithRuleset(float64(r), targetRuleset, tolerance)
					if err != nil {
						return "", err
					}
					builder.WriteString(result)

					if p.TextAfter != "" {
						builder.WriteString(p.TextAfter)
					}
				}
			}

		case *ReplaceRulePart:
			result, err := e.formatNumberWithRuleset(number, p.RulesetName, tolerance)
			if err != nil {
				return "", err
			}
			builder.WriteString(result)
		}
	}

	return builder.String(), nil
}

// 默认规则集映射
var defaultRulesets = map[string]map[FormatPurpose]string{
	"ko": {
		PurposeCardinal: "spellout-cardinal-sinokorean",
	},
}

func getDefaultRuleset(language string, purpose FormatPurpose) string {
	if langMap, ok := defaultRulesets[language]; ok {
		if ruleset, ok := langMap[purpose]; ok {
			return ruleset
		}
	}
	return "spellout-numbering"
}
