package rbnf

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// DecimalFormatOptions 十进制格式化选项
type DecimalFormatOptions struct {
	// UseGrouping 是否使用千位分隔符
	UseGrouping bool
	// MinIntegerDigits 最小整数位数
	MinIntegerDigits int
	// MinFractionDigits 最小小数位数
	MinFractionDigits int
	// MaxFractionDigits 最大小数位数
	MaxFractionDigits int
	// Prefix 前缀（如货币符号）
	Prefix string
	// Suffix 后缀（如百分号）
	Suffix string
}

// FormatDecimal 根据简化的 ICU DecimalFormat 模式格式化数字
func FormatDecimal(value interface{}, pattern string) (string, error) {
	// 转换值为 float64
	var num float64
	switch v := value.(type) {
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
			return "", fmt.Errorf("invalid number string: %w", err)
		}
	default:
		return "", fmt.Errorf("unsupported number type: %T", value)
	}

	// 分割模式为整数和小数部分
	var integerPart, fractionalPart string
	if idx := strings.Index(pattern, "."); idx >= 0 {
		integerPart = pattern[:idx]
		fractionalPart = pattern[idx+1:]
	} else {
		integerPart = pattern
		fractionalPart = ""
	}

	// 确定分组（如千位分隔符）
	grouping := strings.Contains(integerPart, ",")
	minIntegerDigits := strings.Count(strings.ReplaceAll(integerPart, ",", ""), "0")

	// 确定小数位数
	minFractionDigits := strings.Count(fractionalPart, "0")
	maxFractionDigits := len(fractionalPart)

	// 四舍五入到最大小数位数
	roundedValue := math.Round(num*math.Pow(10, float64(maxFractionDigits))) / math.Pow(10, float64(maxFractionDigits))

	// 分割四舍五入后的值为整数和小数部分
	var integerValue, fractionalValue string
	if maxFractionDigits > 0 {
		formatted := fmt.Sprintf("%.*f", maxFractionDigits, roundedValue)
		parts := strings.Split(formatted, ".")
		integerValue = parts[0]
		if len(parts) > 1 {
			fractionalValue = strings.TrimRight(parts[1][:maxFractionDigits], "0")
		}
	} else {
		integerValue = fmt.Sprintf("%.0f", roundedValue)
		fractionalValue = ""
	}

	// 应用整数填充
	if len(integerValue) < minIntegerDigits {
		integerValue = strings.Repeat("0", minIntegerDigits-len(integerValue)) + integerValue
	}

	// 应用分组
	if grouping {
		intVal, _ := strconv.ParseInt(integerValue, 10, 64)
		integerValue = formatWithCommas(intVal)
	}

	// 合并整数和小数部分
	var result string
	if minFractionDigits > 0 {
		if len(fractionalValue) < minFractionDigits {
			fractionalValue = fractionalValue + strings.Repeat("0", minFractionDigits-len(fractionalValue))
		}
		result = integerValue + "." + fractionalValue
	} else {
		result = integerValue
	}

	// 处理百分比和千分比
	if strings.HasSuffix(pattern, "%") {
		result = result + "%"
	} else if strings.HasSuffix(pattern, "‰") {
		result = result + "‰"
	}

	return result, nil
}

// FormatDecimalWithOptions 使用选项格式化十进制数字
func FormatDecimalWithOptions(value float64, opts DecimalFormatOptions) string {
	// 处理负数
	negative := value < 0
	if negative {
		value = -value
	}

	// 四舍五入
	roundedValue := math.Round(value*math.Pow(10, float64(opts.MaxFractionDigits))) / math.Pow(10, float64(opts.MaxFractionDigits))

	// 分割整数和小数部分
	var integerValue, fractionalValue string
	if opts.MaxFractionDigits > 0 {
		formatted := fmt.Sprintf("%.*f", opts.MaxFractionDigits, roundedValue)
		parts := strings.Split(formatted, ".")
		integerValue = parts[0]
		if len(parts) > 1 {
			fractionalValue = strings.TrimRight(parts[1][:opts.MaxFractionDigits], "0")
		}
	} else {
		integerValue = fmt.Sprintf("%.0f", roundedValue)
	}

	// 应用整数填充
	if len(integerValue) < opts.MinIntegerDigits {
		integerValue = strings.Repeat("0", opts.MinIntegerDigits-len(integerValue)) + integerValue
	}

	// 应用分组
	if opts.UseGrouping {
		intVal, _ := strconv.ParseInt(integerValue, 10, 64)
		integerValue = formatWithCommas(intVal)
	}

	// 合并结果
	var result string
	if opts.MinFractionDigits > 0 || len(fractionalValue) > 0 {
		if len(fractionalValue) < opts.MinFractionDigits {
			fractionalValue = fractionalValue + strings.Repeat("0", opts.MinFractionDigits-len(fractionalValue))
		}
		if len(fractionalValue) > 0 || opts.MinFractionDigits > 0 {
			result = integerValue + "." + fractionalValue
		} else {
			result = integerValue
		}
	} else {
		result = integerValue
	}

	// 添加前缀和后缀
	if negative {
		result = "-" + result
	}
	if opts.Prefix != "" {
		result = opts.Prefix + result
	}
	if opts.Suffix != "" {
		result = result + opts.Suffix
	}

	return result
}

// formatWithCommas 为整数添加千位分隔符
func formatWithCommas(n int64) string {
	str := strconv.FormatInt(n, 10)

	// 处理负号
	negative := false
	if str[0] == '-' {
		negative = true
		str = str[1:]
	}

	// 从右到左每三位插入逗号
	var result strings.Builder
	for i, c := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(c)
	}

	if negative {
		return "-" + result.String()
	}
	return result.String()
}
