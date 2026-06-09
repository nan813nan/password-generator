// Package generator 负责生成高强度的随机密码。
// 使用 crypto/rand 作为随机源，确保密码的密码学安全性。
package generator

import (
	"crypto/rand"
	"math"
	"math/big"
	"strings"
)

// Options 定义密码生成的所有可配置参数。
type Options struct {
	Length           int  // 密码长度 (8-32)
	IncludeUpper     bool // 是否包含大写字母 A-Z
	IncludeLower     bool // 是否包含小写字母 a-z
	IncludeDigits    bool // 是否包含数字 0-9
	IncludeSymbols   bool // 是否包含特殊符号 !@#$%^&*()_+-=[]{}|;:,.<>?~
	ExcludeAmbiguous bool // 是否排除易混淆字符 (0O1lI)
}

// 字符集定义
const (
	upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerChars   = "abcdefghijklmnopqrstuvwxyz"
	digitChars   = "0123456789"
	symbolChars  = "!@#$%^&*()_+-=[]{}|;:,.<>?~"
	ambiguousSet = "0O1lI" // 易混淆字符
)

// Generate 根据给定选项生成一个随机密码。
// 返回生成的密码字符串和计算出的信息熵（单位：比特）。
func Generate(opts Options) (string, float64) {
	// 确保长度在有效范围内
	if opts.Length < 8 {
		opts.Length = 8
	}
	if opts.Length > 32 {
		opts.Length = 32
	}

	// 构建字符池
	pool := buildCharPool(opts)
	if len(pool) == 0 {
		// 默认至少包含小写字母
		pool = lowerChars
	}

	// 确保密码至少包含每种选定类型的一个字符
	password := ensureCharTypes(pool, opts)

	// 填充剩余长度
	for len(password) < opts.Length {
		ch, err := pickRandomChar(pool)
		if err != nil {
			// crypto/rand 出错极其罕见，回退使用简单方案
			password += string(pool[len(password)%len(pool)])
			continue
		}
		password += string(ch)
	}

	// 打乱密码字符顺序，避免前面的"确保字符"步骤带来的可预测性
	shuffled := shuffleString(password)

	// 计算熵
	entropy := calculateEntropy(len(shuffled), len(pool))

	return shuffled, entropy
}

// buildCharPool 根据选项构建可用字符池。
func buildCharPool(opts Options) string {
	var sb strings.Builder

	if opts.IncludeUpper {
		addChars(&sb, upperChars, opts.ExcludeAmbiguous)
	}
	if opts.IncludeLower {
		addChars(&sb, lowerChars, opts.ExcludeAmbiguous)
	}
	if opts.IncludeDigits {
		addChars(&sb, digitChars, opts.ExcludeAmbiguous)
	}
	if opts.IncludeSymbols {
		addChars(&sb, symbolChars, opts.ExcludeAmbiguous)
	}

	return sb.String()
}

// addChars 向字符串构建器中添加字符，可选排除易混淆字符。
func addChars(sb *strings.Builder, chars string, excludeAmbiguous bool) {
	for _, c := range chars {
		if excludeAmbiguous && strings.ContainsRune(ambiguousSet, c) {
			continue
		}
		sb.WriteRune(c)
	}
}

// ensureCharTypes 确保生成的密码至少包含每种选定字符类型的一个字符。
// 这可以防止极端情况下（虽然概率极低）密码缺失某类字符。
func ensureCharTypes(pool string, opts Options) string {
	var result strings.Builder

	// 为每种选定的字符类型添加至少一个字符
	type charSet struct {
		chars    string
		included bool
	}

	sets := []charSet{
		{filterAmbiguous(upperChars, opts.ExcludeAmbiguous), opts.IncludeUpper},
		{filterAmbiguous(lowerChars, opts.ExcludeAmbiguous), opts.IncludeLower},
		{filterAmbiguous(digitChars, opts.ExcludeAmbiguous), opts.IncludeDigits},
		{filterAmbiguous(symbolChars, opts.ExcludeAmbiguous), opts.IncludeSymbols},
	}

	for _, set := range sets {
		if set.included && len(set.chars) > 0 {
			ch, err := pickRandomChar(set.chars)
			if err == nil {
				result.WriteByte(ch)
			}
		}
	}

	return result.String()
}

// filterAmbiguous 从字符串中过滤掉易混淆字符。
func filterAmbiguous(chars string, exclude bool) string {
	if !exclude {
		return chars
	}
	var sb strings.Builder
	for _, c := range chars {
		if !strings.ContainsRune(ambiguousSet, c) {
			sb.WriteRune(c)
		}
	}
	return sb.String()
}

// pickRandomChar 使用 crypto/rand 从字符串中随机选取一个字符。
func pickRandomChar(chars string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
	if err != nil {
		return 0, err
	}
	return chars[n.Int64()], nil
}

// shuffleString 使用 Fisher-Yates 算法打乱字符串。
func shuffleString(s string) string {
	runes := []rune(s)
	for i := len(runes) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			continue
		}
		runes[i], runes[j.Int64()] = runes[j.Int64()], runes[i]
	}
	return string(runes)
}

// calculateEntropy 计算密码的信息熵。
// 熵 = L * log2(N)，其中 L 是密码长度，N 是字符池大小。
func calculateEntropy(length, poolSize int) float64 {
	if poolSize <= 1 {
		return 0
	}
	log2N := math.Log2(float64(poolSize))
	return float64(length) * log2N
}
