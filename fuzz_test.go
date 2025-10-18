package rbnf

import (
	"math"
	"testing"
)

// FuzzFormatNumber 模糊测试格式化功能
func FuzzFormatNumber(f *testing.F) {
	// 添加
	f.Add(int64(0))
	f.Add(int64(1))
	f.Add(int64(-1))
	f.Add(int64(42))
	f.Add(int64(100))
	f.Add(int64(1234))
	f.Add(int64(999999))
	f.Add(int64(-1000000))

	engine, err := ForLanguage("en")
	if err != nil {
		f.Fatalf("Failed to load engine: %v", err)
	}

	f.Fuzz(func(t *testing.T, num int64) {
		// 确保不会 panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("FormatNumber panicked with num=%d: %v", num, r)
			}
		}()

		// 测试基数格式化
		result, err := engine.FormatNumber(num, PurposeCardinal, nil, 0)
		if err != nil {
			// 错误是可以接受的，但不应该 panic
			return
		}

		// 结果应该非空
		if result.Text == "" {
			t.Errorf("FormatNumber(%d) returned empty text", num)
		}

		// 至少应该有一个规则集结果
		if len(result.TextByRuleset) == 0 {
			t.Errorf("FormatNumber(%d) returned no rulesets", num)
		}
	})
}

// FuzzParseRule 模糊测试规则解析器
func FuzzParseRule(f *testing.F) {
	// 添加种子语料
	f.Add("0", "zero;")
	f.Add("1", "one;")
	f.Add("10", "ten;")
	f.Add("100", "←← hundred[ →→];")
	f.Add("1000", "←← thousand[ →→];")
	f.Add("-x", "minus →→;")
	f.Add("x.x", "←← point →→;")

	f.Fuzz(func(t *testing.T, valueStr, text string) {
		// 确保不会 panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ParseRule panicked with valueStr=%q, text=%q: %v", valueStr, text, r)
			}
		}()

		// 尝试解析规则
		rule, err := ParseRule(valueStr, text, 10)

		// nil 规则是可以接受的（未识别的规则）
		if err != nil {
			// 错误也是可以接受的
			return
		}

		// 如果成功解析，规则应该有效
		if rule != nil {
			if !rule.Value.IsSpecial && rule.Value.IntValue < 0 {
				t.Errorf("ParseRule(%q, %q) returned negative non-special value", valueStr, text)
			}
		}
	})
}

// FuzzFormatDecimal 模糊测试十进制格式化
func FuzzFormatDecimal(f *testing.F) {
	// 添加种子语料
	f.Add(float64(0), "#,##0.00")
	f.Add(float64(1234.56), "#,##0.00")
	f.Add(float64(-999.99), "#,##0.00")
	f.Add(float64(0.123), "0.0")

	f.Fuzz(func(t *testing.T, num float64, pattern string) {
		// 确保不会 panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("FormatDecimal panicked with num=%f, pattern=%q: %v", num, pattern, r)
			}
		}()

		// 跳过无效的浮点数
		if math.IsNaN(num) || math.IsInf(num, 0) {
			return
		}

		// 尝试格式化
		_, err := FormatDecimal(num, pattern)

		// 错误是可以接受的，但不应该 panic
		if err != nil {
			return
		}
	})
}

// FuzzMultiLanguage 模糊测试多语言格式化
func FuzzMultiLanguage(f *testing.F) {
	// 添加种子语料
	languages := []string{"en", "de", "es", "fr", "zh", "ja", "ko"}

	for _, lang := range languages {
		f.Add(lang, int64(42))
	}

	f.Fuzz(func(t *testing.T, lang string, num int64) {
		// 确保不会 panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Multi-language test panicked with lang=%q, num=%d: %v", lang, num, r)
			}
		}()

		// 尝试加载语言
		engine, err := ForLanguage(lang)
		if err != nil {
			// 不支持的语言是可以接受的
			return
		}

		// 尝试格式化
		result, err := engine.FormatNumber(num, PurposeCardinal, nil, 0)
		if err != nil {
			// 某些数字可能没有规则
			return
		}

		// 结果应该非空
		if result.Text == "" {
			t.Errorf("FormatNumber(%d) in language %s returned empty text", num, lang)
		}
	})
}
