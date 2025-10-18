package rbnf

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
)

// LDML XML 根元素
type LDML struct {
	XMLName  xml.Name  `xml:"ldml"`
	Identity Identity  `xml:"identity"`
	RBNF     RBNFGroup `xml:"rbnf"`
}

// Identity 语言标识
type Identity struct {
	Language Language `xml:"language"`
}

// Language 语言信息
type Language struct {
	Type string `xml:"type,attr"`
}

// RBNFGroup RBNF 分组
type RBNFGroup struct {
	RulesetGroupings []RulesetGrouping `xml:"rulesetGrouping"`
}

// RulesetGrouping 规则集分组
type RulesetGrouping struct {
	Rulesets []XMLRuleset `xml:"ruleset"`
}

// XMLRuleset XML 规则集
type XMLRuleset struct {
	Type   string    `xml:"type,attr"`
	Access string    `xml:"access,attr"`
	Rules  []XMLRule `xml:"rbnfrule"`
}

// XMLRule XML 规则
type XMLRule struct {
	Value string `xml:"value,attr"`
	Radix string `xml:"radix,attr"`
	Text  string `xml:",chardata"`
}

var skipRulesets = map[string]bool{
	"lenient-parse": true,
}

// LoadFromXML 从 XML 数据加载规则
func (e *Engine) LoadFromXML(data []byte) error {
	var ldml LDML
	if err := xml.Unmarshal(data, &ldml); err != nil {
		return fmt.Errorf("failed to parse XML: %w", err)
	}

	// 验证语言
	language := ldml.Identity.Language.Type
	if language != e.Language && !startsWith(e.Language, language) {
		return fmt.Errorf("expected language %s, got %s", e.Language, language)
	}

	// 解析规则集
	for _, grouping := range ldml.RBNF.RulesetGroupings {
		for _, xmlRuleset := range grouping.Rulesets {
			rulesetName := xmlRuleset.Type

			// 跳过某些规则集
			if skipRulesets[rulesetName] {
				continue
			}

			isPrivate := xmlRuleset.Access == "private"

			// 解析规则
			for _, xmlRule := range xmlRuleset.Rules {
				if xmlRule.Text == "" {
					continue
				}

				valueStr := xmlRule.Value
				radix := 10

				if xmlRule.Radix != "" {
					// 提取数字
					re := regexp.MustCompile(`[0-9]+`)
					if match := re.FindString(xmlRule.Radix); match != "" {
						if r, err := strconv.Atoi(match); err == nil {
							radix = r
						}
					}
				}

				e.AddRule(valueStr, xmlRule.Text, rulesetName, radix, isPrivate)
			}
		}
	}

	return nil
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
