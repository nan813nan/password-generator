// Package strength 提供密码强度检测功能。
// 通过多维度分析（长度、字符多样性、常见模式等）给出科学的强度评分。
package strength

import (
	"math"
	"strings"
	"unicode"
)

// Result 表示密码强度检测的完整结果。
type Result struct {
	Score       int      `json:"score"`       // 0-100 的强度评分
	Level       string   `json:"level"`       // 强度等级：弱/中/强/极强
	Entropy     float64  `json:"entropy"`     // 信息熵估算（比特）
	Suggestions []string `json:"suggestions"` // 改进建议列表
}

// 强度等级常量
const (
	LevelVeryWeak   = "极弱"
	LevelWeak       = "弱"
	LevelFair       = "中"
	LevelStrong     = "强"
	LevelVeryStrong = "极强"
)

// Analyze 对给定密码进行全面的强度分析。
func Analyze(password string) Result {
	var result Result
	runes := []rune(password)

	if len(runes) == 0 {
		result.Score = 0
		result.Level = LevelVeryWeak
		result.Suggestions = []string{"请输入密码"}
		return result
	}

	// 多维度分析
	lengthScore := analyzeLength(len(runes))
	diversityScore, charTypes := analyzeDiversity(runes)
	patternPenalty := analyzePatterns(password)
	entropyScore := calcEntropyScore(runes, charTypes)

	// 综合评分：加权求和
	score := lengthScore*0.25 + diversityScore*0.30 + entropyScore*0.30 + patternPenalty*0.15

	// 强制上限
	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}

	result.Score = int(score)
	result.Level = getLevel(result.Score)
	result.Entropy = estimateEntropy(runes, charTypes)
	result.Suggestions = generateSuggestions(password, runes, charTypes, result.Score)

	return result
}

// analyzeLength 分析密码长度并返回分数（0-100）。
func analyzeLength(length int) float64 {
	switch {
	case length < 6:
		return float64(length) * 5 // 最多 25
	case length < 8:
		return 30 + float64(length-6)*10 // 30-40
	case length < 12:
		return 40 + float64(length-8)*10 // 40-70
	case length < 16:
		return 70 + float64(length-12)*5 // 70-85
	case length < 20:
		return 85 + float64(length-16)*3 // 85-97
	default:
		return 100
	}
}

// CharTypeCount 记录密码中包含的各种字符类型数量。
type CharTypeCount struct {
	Upper   int
	Lower   int
	Digit   int
	Symbol  int
	Other   int
	HasUpper  bool
	HasLower  bool
	HasDigit  bool
	HasSymbol bool
}

// analyzeDiversity 分析字符多样性并返回分数和统计信息。
func analyzeDiversity(runes []rune) (float64, CharTypeCount) {
	var ct CharTypeCount

	for _, r := range runes {
		switch {
		case unicode.IsUpper(r):
			ct.Upper++
			ct.HasUpper = true
		case unicode.IsLower(r):
			ct.Lower++
			ct.HasLower = true
		case unicode.IsDigit(r):
			ct.Digit++
			ct.HasDigit = true
		case isSymbol(r):
			ct.Symbol++
			ct.HasSymbol = true
		default:
			ct.Other++
		}
	}

	// 计算可用字符类型数
	typeCount := 0
	if ct.HasUpper {
		typeCount++
	}
	if ct.HasLower {
		typeCount++
	}
	if ct.HasDigit {
		typeCount++
	}
	if ct.HasSymbol {
		typeCount++
	}

	// 基数分：每种字符类型贡献 25 分
	score := float64(typeCount) * 25

	// 分布均匀性加分：如果每种类型至少占 15%，额外加分
	total := len(runes)
	if total > 0 && typeCount >= 2 {
		balanced := true
		if ct.HasUpper && float64(ct.Upper)/float64(total) < 0.15 {
			balanced = false
		}
		if ct.HasLower && float64(ct.Lower)/float64(total) < 0.15 {
			balanced = false
		}
		if balanced && score < 90 {
			score += 10
		}
	}

	return score, ct
}

// isSymbol 判断一个字符是否为特殊符号。
func isSymbol(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

// analyzePatterns 分析常见密码模式并返回惩罚分数（作为负值）。
func analyzePatterns(password string) float64 {
	penalty := 0.0
	lower := strings.ToLower(password)

	// 1. 检测连续重复字符 (如 "aaa", "111")
	if hasRepeatedChars(password, 3) {
		penalty -= 20
	} else if hasRepeatedChars(password, 2) {
		penalty -= 10
	}

	// 2. 检测连续递增/递减序列 (如 "abc", "123", "987")
	if hasSequentialPattern(lower, 3) {
		penalty -= 20
	}

	// 3. 检测键盘模式 (如 "qwerty", "asdfgh")
	if hasKeyboardPattern(lower) {
		penalty -= 25
	}

	// 4. 检测常见弱密码
	if isCommonPassword(lower) {
		penalty -= 40
	}

	// 5. 检测全部为同一类型字符
	runes := []rune(password)
	allSame := true
	if len(runes) > 1 {
		firstType := getCharCategory(runes[0])
		for _, r := range runes[1:] {
			if getCharCategory(r) != firstType {
				allSame = false
				break
			}
		}
	}
	if allSame && len(runes) > 1 {
		penalty -= 30
	}

	return penalty
}

// getCharCategory 返回字符的基本类型。
func getCharCategory(r rune) int {
	switch {
	case unicode.IsUpper(r):
		return 1
	case unicode.IsLower(r):
		return 2
	case unicode.IsDigit(r):
		return 3
	default:
		return 4
	}
}

// hasRepeatedChars 检测是否包含连续重复字符。
func hasRepeatedChars(s string, count int) bool {
	runes := []rune(s)
	consecutive := 1
	for i := 1; i < len(runes); i++ {
		if runes[i] == runes[i-1] {
			consecutive++
			if consecutive >= count {
				return true
			}
		} else {
			consecutive = 1
		}
	}
	return false
}

// hasSequentialPattern 检测是否包含连续递增/递减序列。
func hasSequentialPattern(s string, length int) bool {
	runes := []rune(s)
	for i := 0; i <= len(runes)-length; i++ {
		ascending := true
		descending := true
		for j := 1; j < length; j++ {
			if runes[i+j] != runes[i+j-1]+1 {
				ascending = false
			}
			if runes[i+j] != runes[i+j-1]-1 {
				descending = false
			}
		}
		if ascending || descending {
			return true
		}
	}
	return false
}

// 常见键盘模式
var keyboardPatterns = []string{
	"qwerty", "qwertz", "azerty",
	"asdfgh", "zxcvbn",
	"1qaz", "2wsx", "3edc", "4rfv",
	"qaz", "wsx", "edc", "rfv",
}

// hasKeyboardPattern 检测是否包含键盘布局模式。
func hasKeyboardPattern(s string) bool {
	for _, pattern := range keyboardPatterns {
		if strings.Contains(s, pattern) {
			return true
		}
	}
	return false
}

// 常见弱密码列表
var commonPasswords = map[string]bool{
	"password": true, "123456": true, "12345678": true,
	"qwerty": true, "abc123": true, "monkey": true,
	"1234567": true, "letmein": true, "trustno1": true,
	"dragon": true, "baseball": true, "iloveyou": true,
	"master": true, "sunshine": true, "ashley": true,
	"bailey": true, "shadow": true, "123123": true,
	"654321": true, "superman": true, "qazwsx": true,
	"michael": true, "football": true, "admin": true,
	"welcome": true, "1234567890": true, "000000": true,
	"111111": true, "666666": true, "888888": true,
	"test": true, "guest": true, "root": true,
}

// isCommonPassword 检测是否为常见弱密码。
func isCommonPassword(s string) bool {
	return commonPasswords[s]
}

// calcEntropyScore 基于字符池大小和长度计算熵值分数。
func calcEntropyScore(runes []rune, ct CharTypeCount) float64 {
	// 估算字符池大小
	poolSize := 0
	if ct.HasLower {
		poolSize += 26
	}
	if ct.HasUpper {
		poolSize += 26
	}
	if ct.HasDigit {
		poolSize += 10
	}
	if ct.HasSymbol {
		poolSize += 32
	}
	// 如果未检测到任何类型，猜测至少是小写字母
	if poolSize == 0 {
		poolSize = 26
	}

	// 熵 = L * log2(N)
	entropy := float64(len(runes)) * math.Log2(float64(poolSize))

	// 将熵映射到 0-100 分
	// ~28 bits = 弱, ~50 bits = 中, ~80 bits = 强, ~100+ bits = 极强
	switch {
	case entropy >= 128:
		return 100
	case entropy >= 100:
		return 85 + (entropy-100)*0.5
	case entropy >= 80:
		return 70 + (entropy-80)*0.75
	case entropy >= 60:
		return 50 + (entropy-60)*1.0
	case entropy >= 40:
		return 30 + (entropy-40)*1.0
	case entropy >= 20:
		return 10 + (entropy-20)*1.0
	default:
		return entropy * 0.5
	}
}

// estimateEntropy 估算密码的信息熵。
func estimateEntropy(runes []rune, ct CharTypeCount) float64 {
	poolSize := 0
	if ct.HasLower {
		poolSize += 26
	}
	if ct.HasUpper {
		poolSize += 26
	}
	if ct.HasDigit {
		poolSize += 10
	}
	if ct.HasSymbol {
		poolSize += 32
	}
	if poolSize == 0 {
		poolSize = 26
	}
	return float64(len(runes)) * math.Log2(float64(poolSize))
}

// getLevel 根据分数返回强度等级。
func getLevel(score int) string {
	switch {
	case score >= 80:
		return LevelVeryStrong
	case score >= 60:
		return LevelStrong
	case score >= 40:
		return LevelFair
	case score >= 20:
		return LevelWeak
	default:
		return LevelVeryWeak
	}
}

// generateSuggestions 根据分析结果生成改进建议。
func generateSuggestions(original string, runes []rune, ct CharTypeCount, score int) []string {
	var suggestions []string

	if score >= 80 {
		return suggestions // 不需要建议
	}

	// 长度建议
	if len(runes) < 12 {
		suggestions = append(suggestions, "建议将密码长度增加到至少12个字符")
	} else if len(runes) < 16 && score < 70 {
		suggestions = append(suggestions, "增加密码长度可以提高安全性")
	}

	// 字符类型建议
	if !ct.HasUpper {
		suggestions = append(suggestions, "添加大写字母 (A-Z)")
	}
	if !ct.HasLower {
		suggestions = append(suggestions, "添加小写字母 (a-z)")
	}
	if !ct.HasDigit {
		suggestions = append(suggestions, "添加数字 (0-9)")
	}
	if !ct.HasSymbol {
		suggestions = append(suggestions, "添加特殊符号 (如 !@#$%^&*)")
	}

	// 模式问题建议
	lower := strings.ToLower(original)
	if hasRepeatedChars(original, 3) {
		suggestions = append(suggestions, "避免使用连续重复的字符（如 aaa）")
	}
	if hasSequentialPattern(lower, 3) {
		suggestions = append(suggestions, "避免使用连续递增或递减的字符序列（如 abc、123）")
	}
	if hasKeyboardPattern(lower) {
		suggestions = append(suggestions, "避免使用键盘布局模式（如 qwerty）")
	}

	// 去重：避免重复建议
	seen := make(map[string]bool)
	var unique []string
	for _, s := range suggestions {
		if !seen[s] {
			seen[s] = true
			unique = append(unique, s)
		}
	}

	return unique
}
