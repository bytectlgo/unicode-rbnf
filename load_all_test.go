package rbnf

import (
	"testing"
)

func TestLoadAllLanguages(t *testing.T) {
	languages, err := GetSupportedLanguages()
	if err != nil {
		t.Fatalf("GetSupportedLanguages failed: %v", err)
	}

	if len(languages) == 0 {
		t.Fatal("No languages found")
	}

	t.Logf("Found %d supported languages", len(languages))

	// 尝试加载每种语言
	failCount := 0
	for _, lang := range languages {
		engine, err := ForLanguage(lang)
		if err != nil {
			t.Errorf("Failed to load language %s: %v", lang, err)
			failCount++
			continue
		}

		// 尝试格式化一个简单的数字
		_, err = engine.FormatNumber(1, PurposeCardinal, nil, 0)
		if err != nil {
			t.Errorf("Failed to format number 1 in language %s: %v", lang, err)
			failCount++
		}
	}

	if failCount > 0 {
		t.Errorf("%d languages failed to load or format", failCount)
	}
}

func TestGetSupportedLanguages(t *testing.T) {
	languages, err := GetSupportedLanguages()
	if err != nil {
		t.Fatalf("GetSupportedLanguages failed: %v", err)
	}

	// 应该至少有常见的语言
	commonLanguages := []string{"en", "de", "es", "fr", "it", "ja", "ko", "zh"}
	for _, lang := range commonLanguages {
		found := false
		for _, supported := range languages {
			if supported == lang {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected common language %s not found in supported languages", lang)
		}
	}

	// 排除的语言不应该在列表中
	excludedLanguages := []string{"root", "es_419", "en_001", "nb"}
	for _, lang := range excludedLanguages {
		for _, supported := range languages {
			if supported == lang {
				t.Errorf("Excluded language %s should not be in supported languages", lang)
			}
		}
	}
}
