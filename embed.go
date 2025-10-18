package rbnf

import (
	"embed"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed rbnf/*.xml
var rbnfFiles embed.FS

// 不加载这些 XML 文件
var excludedXMLNames = map[string]bool{
	"root":   true,
	"es_419": true,
	"en_001": true,
	"nb":     true,
}

// ForLanguage 为指定语言加载 XML 规则并构造引擎
func ForLanguage(language string) (*Engine, error) {
	xmlPath := fmt.Sprintf("rbnf/%s.xml", language)

	data, err := rbnfFiles.ReadFile(xmlPath)
	if err != nil {
		return nil, fmt.Errorf("language %s is not supported: %w", language, err)
	}

	engine := NewEngine(language)
	if err := engine.LoadFromXML(data); err != nil {
		return nil, fmt.Errorf("failed to load XML for language %s: %w", language, err)
	}

	return engine, nil
}

// GetSupportedLanguages 返回支持的语言代码列表
func GetSupportedLanguages() ([]string, error) {
	entries, err := rbnfFiles.ReadDir("rbnf")
	if err != nil {
		return nil, fmt.Errorf("failed to read rbnf directory: %w", err)
	}

	var languages []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".xml") {
			continue
		}

		lang := strings.TrimSuffix(name, ".xml")
		if !excludedXMLNames[lang] {
			languages = append(languages, lang)
		}
	}

	sort.Strings(languages)
	return languages, nil
}

// MustForLanguage 为指定语言加载引擎，如果失败则 panic
func MustForLanguage(language string) *Engine {
	engine, err := ForLanguage(language)
	if err != nil {
		panic(err)
	}
	return engine
}

// GetXMLPath 获取语言的 XML 文件路径（用于调试）
func GetXMLPath(language string) string {
	return filepath.Join("rbnf", language+".xml")
}
