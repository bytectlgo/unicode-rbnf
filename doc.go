/*
Package rbnf 提供了基于规则的数字格式化（RBNF）功能，使用 Unicode CLDR 数据。

这个库可以将数字转换为多种语言的文本拼写形式，支持 87+ 种语言。

基本用法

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

支持的格式化目的

- PurposeCardinal: 基数（one, two, three）
- PurposeOrdinal: 序数（first, second, third）
- PurposeYear: 年份（nineteen ninety-nine）

多语言支持

该库支持 87+ 种语言，包括：

	en (英语), de (德语), es (西班牙语), fr (法语), zh (中文),
	ja (日语), ko (韩语), ru (俄语), ar (阿拉伯语), hi (印地语)

等等。使用 GetSupportedLanguages() 获取完整列表。

特殊值

支持格式化特殊数值：

  - 负数：engine.FormatNumber(-5, ...) → "minus five"
  - NaN：engine.FormatNumber(math.NaN(), ...) → "not a number"
  - 无穷大：engine.FormatNumber(math.Inf(1), ...) → "infinity"
  - 小数：engine.FormatNumber(3.14, ...) → "three point one four"

性能

这是一个纯 Go 实现，没有外部依赖，性能优异：

  - 格式化简单数字：~1400 ns/op
  - 格式化大数字：~3800 ns/op
  - 格式化小数：~1900 ns/op
  - 并发安全，Engine 实例可以在多个 goroutine 间共享

更多信息

查看项目 GitHub 仓库获取更多示例和文档：
https://github.com/bytectlgo/unicode-rbnf
*/
package rbnf
