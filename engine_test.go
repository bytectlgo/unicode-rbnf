package rbnf

import (
	"testing"
)

func TestParseText(t *testing.T) {
	rule, err := ParseRule("1", "one;", 10)
	if err != nil {
		t.Fatalf("ParseRule failed: %v", err)
	}
	if rule == nil {
		t.Fatal("ParseRule returned nil")
	}

	if rule.Value.IsSpecial {
		t.Error("Expected non-special rule")
	}
	if rule.Value.IntValue != 1 {
		t.Errorf("Expected value 1, got %d", rule.Value.IntValue)
	}

	if len(rule.Parts) != 1 {
		t.Fatalf("Expected 1 part, got %d", len(rule.Parts))
	}

	textPart, ok := rule.Parts[0].(*TextRulePart)
	if !ok {
		t.Fatal("Expected TextRulePart")
	}
	if textPart.Text != "one" {
		t.Errorf("Expected 'one', got '%s'", textPart.Text)
	}
}

func TestParseSub(t *testing.T) {
	rule, err := ParseRule("100", "←← hundred[ →→];", 10)
	if err != nil {
		t.Fatalf("ParseRule failed: %v", err)
	}
	if rule == nil {
		t.Fatal("ParseRule returned nil")
	}

	if len(rule.Parts) != 3 {
		t.Fatalf("Expected 3 parts, got %d", len(rule.Parts))
	}

	// 第一部分：商替换
	subPart1, ok := rule.Parts[0].(*SubRulePart)
	if !ok {
		t.Fatal("Expected SubRulePart for part 0")
	}
	if subPart1.Type != SubTypeQuotient {
		t.Error("Expected SubTypeQuotient")
	}

	// 第二部分：文本
	textPart, ok := rule.Parts[1].(*TextRulePart)
	if !ok {
		t.Fatal("Expected TextRulePart for part 1")
	}
	if textPart.Text != " hundred" {
		t.Errorf("Expected ' hundred', got '%s'", textPart.Text)
	}

	// 第三部分：可选余数替换
	subPart2, ok := rule.Parts[2].(*SubRulePart)
	if !ok {
		t.Fatal("Expected SubRulePart for part 2")
	}
	if subPart2.Type != SubTypeRemainder {
		t.Error("Expected SubTypeRemainder")
	}
	if !subPart2.IsOptional {
		t.Error("Expected optional")
	}
	if subPart2.TextBefore != " " {
		t.Errorf("Expected ' ' before, got '%s'", subPart2.TextBefore)
	}
}

func TestParseRulesetName(t *testing.T) {
	rule, err := ParseRule("100", "←%spellout-cardinal-masculine←­hundert[­→→];", 10)
	if err != nil {
		t.Fatalf("ParseRule failed: %v", err)
	}
	if rule == nil {
		t.Fatal("ParseRule returned nil")
	}

	if len(rule.Parts) < 1 {
		t.Fatal("Expected at least 1 part")
	}

	subPart, ok := rule.Parts[0].(*SubRulePart)
	if !ok {
		t.Fatal("Expected SubRulePart")
	}

	if subPart.RulesetName == nil {
		t.Fatal("Expected ruleset name")
	}
	if *subPart.RulesetName != "spellout-cardinal-masculine" {
		t.Errorf("Expected 'spellout-cardinal-masculine', got '%s'", *subPart.RulesetName)
	}
}

func TestFindRule(t *testing.T) {
	engine := NewEngine("en")
	engine.AddRule("2", "two;", "spellout-numbering", 10, false)
	engine.AddRule("20", "twenty[-→→];", "spellout-numbering", 10, false)
	engine.AddRule("100", "←← hundred[ →→];", "spellout-numbering", 10, false)

	ruleset := engine.Rulesets["spellout-numbering"]

	rule2 := ruleset.FindRule(2, DefaultTolerance, engine.Rulesets)
	if rule2 == nil || rule2.Value.IntValue != 2 {
		t.Error("Expected rule with value 2")
	}

	rule20 := ruleset.FindRule(25, DefaultTolerance, engine.Rulesets)
	if rule20 == nil || rule20.Value.IntValue != 20 {
		t.Error("Expected rule with value 20")
	}

	rule100 := ruleset.FindRule(222, DefaultTolerance, engine.Rulesets)
	if rule100 == nil || rule100.Value.IntValue != 100 {
		t.Error("Expected rule with value 100")
	}
}

func TestFormatNumber(t *testing.T) {
	engine := NewEngine("en")
	engine.AddRule("2", "two;", "spellout-cardinal", 10, false)
	engine.AddRule("20", "twenty[-→→];", "spellout-cardinal", 10, false)
	engine.AddRule("100", "←← hundred[ →→];", "spellout-cardinal", 10, false)

	result, err := engine.FormatNumber(222, PurposeCardinal, []string{"spellout-cardinal"}, 0)
	if err != nil {
		t.Fatalf("FormatNumber failed: %v", err)
	}

	expected := "two hundred twenty-two"
	if result.Text != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result.Text)
	}
}

func TestZeroRules(t *testing.T) {
	engine := NewEngine("en")
	engine.AddRule("0", "abc=%ruleset_2=def;", "ruleset_1", 10, false)
	engine.AddRule("0", " efg=%ruleset_3= hij;", "ruleset_2", 10, false)
	engine.AddRule("1", "one;", "ruleset_3", 10, false)

	result, err := engine.FormatNumber(1, PurposeCardinal, []string{"ruleset_1"}, 0)
	if err != nil {
		t.Fatalf("FormatNumber failed: %v", err)
	}

	expected := "abc efgone hijdef"
	if result.Text != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result.Text)
	}
}

func TestNoRulesForNumber(t *testing.T) {
	engine := NewEngine("en")

	_, err := engine.FormatNumber(1, PurposeCardinal, []string{"does_not_exist"}, 0)
	if err == nil {
		t.Error("Expected error for non-existent ruleset")
	}
}
