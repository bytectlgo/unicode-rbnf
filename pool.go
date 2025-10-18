package rbnf

import (
	"strings"
	"sync"
)

// 字符串构建器池，用于减少内存分配
var stringBuilderPool = sync.Pool{
	New: func() interface{} {
		return &strings.Builder{}
	},
}

// getStringBuilder 从池中获取一个字符串构建器
func getStringBuilder() *strings.Builder {
	sb := stringBuilderPool.Get().(*strings.Builder)
	sb.Reset()
	return sb
}

// putStringBuilder 将字符串构建器放回池中
func putStringBuilder(sb *strings.Builder) {
	// 如果构建器太大，不放回池中以避免内存泄漏
	if sb.Cap() > 1024 {
		return
	}
	stringBuilderPool.Put(sb)
}

// 常用字符串缓存，避免重复分配
var commonStrings = struct {
	sync.Once
	cache map[string]string
}{
	cache: make(map[string]string),
}

// internString 字符串驻留，对于常用字符串返回缓存的副本
func internString(s string) string {
	// 只缓存短字符串（< 32 字符）
	if len(s) > 32 {
		return s
	}

	commonStrings.Do(func() {
		// 初始化常用字符串
		commonStrings.cache["zero"] = "zero"
		commonStrings.cache["one"] = "one"
		commonStrings.cache["two"] = "two"
		commonStrings.cache["three"] = "three"
		commonStrings.cache["four"] = "four"
		commonStrings.cache["five"] = "five"
		commonStrings.cache["six"] = "six"
		commonStrings.cache["seven"] = "seven"
		commonStrings.cache["eight"] = "eight"
		commonStrings.cache["nine"] = "nine"
		commonStrings.cache["ten"] = "ten"
		commonStrings.cache["hundred"] = "hundred"
		commonStrings.cache["thousand"] = "thousand"
		commonStrings.cache["million"] = "million"
		commonStrings.cache["billion"] = "billion"
		commonStrings.cache["minus"] = "minus"
		commonStrings.cache["point"] = "point"
	})

	if cached, ok := commonStrings.cache[s]; ok {
		return cached
	}

	return s
}
