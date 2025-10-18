package main

import (
	"fmt"
	"math"

	rbnf "github.com/bytectlgo/unicode-rbnf"
)

func main() {
	fmt.Println("=== Unicode RBNF Go 示例 ===")

	// 示例 1: 英语基数
	fmt.Println("示例 1: 英语基数")
	enEngine, err := rbnf.ForLanguage("en")
	if err != nil {
		panic(err)
	}

	numbers := []int{7, 42, 100, 1234, 1000000}
	for _, num := range numbers {
		result, _ := enEngine.FormatNumber(num, rbnf.PurposeCardinal, nil, 0)
		fmt.Printf("  %d -> %s\n", num, result.Text)
	}

	// 示例 2: 不同的格式化目的
	fmt.Println("\n示例 2: 不同的格式化目的（英语）")

	// 基数
	result, _ := enEngine.FormatNumber(1999, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  基数: 1999 -> %s\n", result.Text)

	// 年份
	result, _ = enEngine.FormatNumber(1999, rbnf.PurposeYear, nil, 0)
	fmt.Printf("  年份: 1999 -> %s\n", result.Text)

	// 序数
	result, _ = enEngine.FormatNumber(11, rbnf.PurposeOrdinal, nil, 0)
	fmt.Printf("  序数: 11 -> %s\n", result.Text)

	// 示例 3: 多种语言
	fmt.Println("\n示例 3: 多种语言")

	// 德语
	deEngine, _ := rbnf.ForLanguage("de")
	result, _ = deEngine.FormatNumber(42, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  德语: 42 -> %s\n", result.Text)

	// 西班牙语
	esEngine, _ := rbnf.ForLanguage("es")
	result, _ = esEngine.FormatNumber(42, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  西班牙语: 42 -> %s\n", result.Text)

	// 法语
	frEngine, _ := rbnf.ForLanguage("fr")
	result, _ = frEngine.FormatNumber(42, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  法语: 42 -> %s\n", result.Text)

	// 中文
	zhEngine, _ := rbnf.ForLanguage("zh")
	result, _ = zhEngine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  中文: 1234 -> %s\n", result.Text)

	// 日语
	jaEngine, _ := rbnf.ForLanguage("ja")
	result, _ = jaEngine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  日语: 1234 -> %s\n", result.Text)

	// 韩语
	koEngine, _ := rbnf.ForLanguage("ko")
	result, _ = koEngine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  韩语: 1234 -> %s\n", result.Text)

	// 示例 4: 特殊值
	fmt.Println("\n示例 4: 特殊值（英语）")

	result, _ = enEngine.FormatNumber(-5, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  负数: -5 -> %s\n", result.Text)

	result, _ = enEngine.FormatNumber(math.NaN(), rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  NaN -> %s\n", result.Text)

	result, _ = enEngine.FormatNumber(math.Inf(1), rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  Infinity -> %s\n", result.Text)

	// 示例 5: 小数
	fmt.Println("\n示例 5: 小数（英语）")

	result, _ = enEngine.FormatNumber(3.14, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  3.14 -> %s\n", result.Text)

	result, _ = enEngine.FormatNumber(0.0123, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  0.0123 -> %s\n", result.Text)

	// 示例 6: 德语的多种形式
	fmt.Println("\n示例 6: 德语的多种形式（数字 1）")
	result, _ = deEngine.FormatNumber(1, rbnf.PurposeCardinal, nil, 0)
	fmt.Printf("  默认: %s\n", result.Text)
	fmt.Println("  所有形式:")
	for ruleset, text := range result.TextByRuleset {
		fmt.Printf("    %s: %s\n", ruleset, text)
	}

	// 示例 7: 列出所有支持的语言
	fmt.Println("\n示例 7: 支持的语言")
	languages, _ := rbnf.GetSupportedLanguages()
	fmt.Printf("  共支持 %d 种语言\n", len(languages))
	fmt.Printf("  前 10 种: %v\n", languages[:10])
}
