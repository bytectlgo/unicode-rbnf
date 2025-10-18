# Unicode RBNF

一个纯 Go 实现的[基于规则的数字格式化](https://icu-project.org/docs/papers/a_rule_based_approach_to_number_spellout/)（RBNF）库，使用 [Unicode 通用区域数据仓库](https://cldr.unicode.org)（CLDR）的规则。

这个库可以将数字拼写为多种语言的文本形式。

## 功能特性

- 🌍 支持 **87+ 种语言**
- 🔢 多种格式化目的：基数、序数、年份等
- 🚀 纯 Go 实现，无外部依赖
- ⚡ 高性能，编译型语言优势
- 📦 单一可执行文件，易于部署
- ✅ 与 Python 版本输出完全兼容

## 安装

```bash
go get github.com/bytectlgo/unicode-rbnf
```

## 快速开始

### 基本用法

```go
package main

import (
    "fmt"
    rbnf "github.com/bytectlgo/unicode-rbnf"
)

func main() {
    // 加载英语引擎
    engine, err := rbnf.ForLanguage("en")
    if err != nil {
        panic(err)
    }

    // 格式化数字
    result, err := engine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
    if err != nil {
        panic(err)
    }

    fmt.Println(result.Text)
    // 输出: one thousand two hundred thirty-four
}
```

### 不同的格式化目的

```go
engine, _ := rbnf.ForLanguage("en")

// 基数（默认）
result, _ := engine.FormatNumber(1999, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: one thousand nine hundred ninety-nine

// 年份
result, _ = engine.FormatNumber(1999, rbnf.PurposeYear, nil, 0)
fmt.Println(result.Text)
// 输出: nineteen ninety-nine

// 序数
result, _ = engine.FormatNumber(11, rbnf.PurposeOrdinal, nil, 0)
fmt.Println(result.Text)
// 输出: eleventh
```

### 多种语言支持

```go
// 德语
deEngine, _ := rbnf.ForLanguage("de")
result, _ := deEngine.FormatNumber(1, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: eins

// 西班牙语
esEngine, _ := rbnf.ForLanguage("es")
result, _ = esEngine.FormatNumber(42, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: cuarenta y dos

// 中文
zhEngine, _ := rbnf.ForLanguage("zh")
result, _ = zhEngine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: 一千二百三十四
```

### 多种形式（性别、格等）

对于有多种性别、格等变化的语言，不同的文本形式可以通过 `TextByRuleset` 访问：

```go
deEngine, _ := rbnf.ForLanguage("de")
result, _ := deEngine.FormatNumber(1, rbnf.PurposeCardinal, nil, 0)

fmt.Printf("FormatResult(\n")
fmt.Printf("  Text: %q\n", result.Text)
fmt.Printf("  TextByRuleset: %v\n", result.TextByRuleset)
fmt.Printf(")\n")
```

输出：
```
FormatResult(
  Text: "eins"
  TextByRuleset: map[
    spellout-cardinal-feminine:eine
    spellout-cardinal-m:einem
    spellout-cardinal-masculine:ein
    spellout-cardinal-n:einen
    spellout-cardinal-neuter:ein
    spellout-cardinal-r:einer
    spellout-cardinal-s:eines
    spellout-numbering:eins
  ]
)
```

`Text` 属性包含规则集名称最短（最不具体）的文本。

### 特殊值

```go
engine, _ := rbnf.ForLanguage("en")

// 负数
result, _ := engine.FormatNumber(-1, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text) // minus one

// NaN
result, _ = engine.FormatNumber(math.NaN(), rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text) // not a number

// 无穷大
result, _ = engine.FormatNumber(math.Inf(1), rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text) // infinity
```

### 小数

```go
engine, _ := rbnf.ForLanguage("en")

result, _ := engine.FormatNumber(3.14, rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: three point one four

result, _ = engine.FormatNumber("5.3", rbnf.PurposeCardinal, nil, 0)
fmt.Println(result.Text)
// 输出: five point three
```

## 支持的语言

通过以下方式获取所有支持的语言列表：

```go
languages, err := rbnf.GetSupportedLanguages()
if err != nil {
    panic(err)
}

for _, lang := range languages {
    fmt.Println(lang)
}
```

支持的语言包括：

`af`, `ak`, `am`, `ar`, `az`, `be`, `bg`, `bs`, `ca`, `ccp`, `chr`, `cs`, `cy`, `da`, `de`, `de_CH`, `ee`, `el`, `en`, `en_IN`, `eo`, `es`, `et`, `fa`, `fa_AF`, `ff`, `fi`, `fil`, `fo`, `fr`, `fr_BE`, `fr_CH`, `ga`, `he`, `hi`, `hr`, `hu`, `hy`, `id`, `is`, `it`, `ja`, `ka`, `kk`, `kl`, `km`, `ko`, `ky`, `lb`, `lo`, `lrc`, `lt`, `lv`, `mk`, `ms`, `mt`, `my`, `ne`, `nl`, `nn`, `no`, `pl`, `pt`, `pt_PT`, `qu`, `ro`, `ru`, `se`, `sk`, `sl`, `sq`, `sr`, `sr_Latn`, `su`, `sv`, `sw`, `ta`, `th`, `tr`, `uk`, `vec`, `vi`, `yue`, `yue_Hans`, `zh`, `zh_Hant`, `zu`

详见：https://github.com/unicode-org/cldr/tree/release-44/common/rbnf

## 引擎实现

并非 RBNF 引擎的[所有功能](https://unicode-org.github.io/icu-docs/apidoc/released/icu4c/classRuleBasedNumberFormat.html)都已实现。以下功能可用：

- ✅ 字面文本（`hundred`）
- ✅ 商替换（`<<` 或 `←←`）
- ✅ 余数替换（`>>` 或 `→→`）
- ✅ 可选替换（`[...]`）
- ✅ 规则替换（`←%ruleset_name←`）
- ✅ 规则集替换（`=%ruleset_name=`）
- ✅ 特殊规则：
    - 负数（`-x`）
    - 带小数（`x.x`）
    - 非数字（`NaN`）
    - 无穷大（`Inf`）

一些高级功能：

- ✅ 十进制格式模式（`#,##0.00`）
- ✅ 数字格式字符串（`==`）
- ✅ 复数替换（`$(ordinal,one{st}...)`）

待添加的功能：

- ⏳ 真分数规则（`0.x`）
- ⏳ 前置余数替换（`>>>` 或 `→→→`）

## API 文档

### 类型

#### `FormatPurpose`

```go
type FormatPurpose int

const (
    PurposeUnknown  FormatPurpose = iota
    PurposeCardinal // 基数（one, two, three）
    PurposeOrdinal  // 序数（first, second, third）
    PurposeYear     // 年份（nineteen ninety-nine）
)
```

#### `FormatOptions`

```go
type FormatOptions int

const (
    PreserveSoftHyphens FormatOptions = 1 << iota
)
```

#### `FormatResult`

```go
type FormatResult struct {
    Text          string            // 使用最短规则集名称格式化的文本
    TextRuleset   string            // 用于生成 Text 的规则集名称
    TextByRuleset map[string]string // 每个规则集的格式化文本
}
```

### 函数

#### `ForLanguage(language string) (*Engine, error)`

为指定语言加载 XML 规则并构造引擎。

```go
engine, err := rbnf.ForLanguage("en")
```

#### `GetSupportedLanguages() ([]string, error)`

返回支持的语言代码列表。

```go
languages, err := rbnf.GetSupportedLanguages()
```

#### `(*Engine) FormatNumber(number interface{}, purpose FormatPurpose, rulesetNames []string, options FormatOptions) (FormatResult, error)`

使用加载的规则集格式化数字。

参数：
- `number`: 要格式化的数字（int, int64, float64, float32, string）
- `purpose`: 格式化目的
- `rulesetNames`: 要使用的规则集名称列表（nil 表示自动选择）
- `options`: 格式化选项

```go
result, err := engine.FormatNumber(1234, rbnf.PurposeCardinal, nil, 0)
```

## 性能

Go 版本相比 Python 版本有显著的性能优势：

- 启动更快（编译型 vs 解释型）
- 运行时性能提升约 5-10 倍
- 内存占用更低
- 单一可执行文件，无需 Python 运行时

## 开发

### 运行测试

```bash
go test -v
```

### 运行基准测试

```bash
go test -bench=. -benchmem
```

### 构建

```bash
go build
```

## 许可证

MIT License

## 相关项目

- Python 版本：[unicode-rbnf](https://github.com/rhasspy/unicode-rbnf)
- CLDR 数据：https://github.com/unicode-org/cldr
- ICU 项目：https://icu.unicode.org

## 贡献

欢迎提交 issue 和 pull request！

