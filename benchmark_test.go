package rbnf

import (
	"testing"
)

func BenchmarkFormatNumberSimple(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.FormatNumber(42, PurposeCardinal, nil, 0)
	}
}

func BenchmarkFormatNumberLarge(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.FormatNumber(1234567, PurposeCardinal, nil, 0)
	}
}

func BenchmarkFormatNumberFractional(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.FormatNumber(3.14159, PurposeCardinal, nil, 0)
	}
}

func BenchmarkFormatNumberOrdinal(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.FormatNumber(11, PurposeOrdinal, nil, 0)
	}
}

func BenchmarkLoadLanguage(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = ForLanguage("en")
	}
}

func BenchmarkParseRule(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = ParseRule("100", "←← hundred[ →→];", 10)
	}
}

func BenchmarkFormatNumberMultiLanguage(b *testing.B) {
	languages := []string{"en", "de", "es", "fr", "zh", "ja", "ko"}
	engines := make(map[string]*Engine)

	for _, lang := range languages {
		engine, err := ForLanguage(lang)
		if err != nil {
			b.Fatalf("Failed to load language %s: %v", lang, err)
		}
		engines[lang] = engine
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lang := languages[i%len(languages)]
		_, _ = engines[lang].FormatNumber(1234, PurposeCardinal, nil, 0)
	}
}

func BenchmarkDecimalFormat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = FormatDecimal(1234.567, "#,##0.00")
	}
}

// 并发基准测试
func BenchmarkFormatNumberParallel(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = engine.FormatNumber(42, PurposeCardinal, nil, 0)
		}
	})
}

// 内存分配基准测试
func BenchmarkFormatNumberAllocs(b *testing.B) {
	engine, err := ForLanguage("en")
	if err != nil {
		b.Fatalf("Failed to load engine: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = engine.FormatNumber(1234, PurposeCardinal, nil, 0)
	}
}
