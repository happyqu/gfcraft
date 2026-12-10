package strutil

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/microcosm-cc/bluemonday"
)

const (
	// ChineseCharLengthOne 表示中文按 1 个字符计算。
	ChineseCharLengthOne = 1
	// ChineseCharLengthTwo 表示中文按 2 个字符计算。
	ChineseCharLengthTwo = 2
)

// ByteLength 返回字符串占用的字节数，适合判断存储长度或协议字节长度。
func ByteLength(value string) int {
	return len(value)
}

// RuneLength 返回字符串的统一码字符数量，中文、英文、表情都按 1 个字符计算。
func RuneLength(value string) int {
	return len([]rune(value))
}

// StringLength 返回字符串的业务逻辑长度，chineseCharLength 可指定中文按 1 或 2 个字符计算。
func StringLength(value string, chineseCharLength int) int {
	if chineseCharLength != ChineseCharLengthTwo {
		chineseCharLength = ChineseCharLengthOne
	}

	length := 0
	for _, r := range value {
		if IsChineseRune(r) {
			length += chineseCharLength
			continue
		}
		length++
	}

	return length
}

// IsStringLength 判断字符串逻辑长度是否在闭区间 [min, max] 内，max 小于 0 时表示不限制最大长度。
func IsStringLength(value string, min int, max int, chineseCharLength int) bool {
	length := StringLength(value, chineseCharLength)
	if length < min {
		return false
	}
	if max >= 0 && length > max {
		return false
	}

	return true
}

// Substr 按统一码字符安全截取字符串，避免中文被字节截断；start 为负数时从末尾倒数。
func Substr(value string, start int, length int) string {
	if length <= 0 || value == "" {
		return ""
	}

	runes := []rune(value)
	size := len(runes)
	if start < 0 {
		start = size + start
	}
	if start < 0 {
		start = 0
	}
	if start >= size {
		return ""
	}

	end := start + length
	if end > size {
		end = size
	}

	return string(runes[start:end])
}

// Left 返回字符串左侧指定数量的统一码字符，适合截取中文混排文本。
func Left(value string, length int) string {
	return Substr(value, 0, length)
}

// Right 返回字符串右侧指定数量的统一码字符，适合截取中文混排文本。
func Right(value string, length int) string {
	if length <= 0 || value == "" {
		return ""
	}

	runes := []rune(value)
	if length >= len(runes) {
		return value
	}

	return string(runes[len(runes)-length:])
}

// Truncate 将字符串截断到最大逻辑长度，并在发生截断时追加后缀；后缀长度包含在 max 内。
func Truncate(value string, max int, suffix string, chineseCharLength int) string {
	if max <= 0 {
		return ""
	}
	if StringLength(value, chineseCharLength) <= max {
		return value
	}

	suffixLength := StringLength(suffix, chineseCharLength)
	if suffixLength >= max {
		return CutByLength(suffix, max, chineseCharLength)
	}

	return CutByLength(value, max-suffixLength, chineseCharLength) + suffix
}

// CutByLength 按业务逻辑长度截取字符串，不会截断中文或其他统一码字符。
func CutByLength(value string, max int, chineseCharLength int) string {
	if max <= 0 || value == "" {
		return ""
	}
	if chineseCharLength != ChineseCharLengthTwo {
		chineseCharLength = ChineseCharLengthOne
	}

	var builder strings.Builder
	length := 0
	for _, r := range value {
		step := 1
		if IsChineseRune(r) {
			step = chineseCharLength
		}
		if length+step > max {
			break
		}
		builder.WriteRune(r)
		length += step
	}

	return builder.String()
}

// IsBlank 判断字符串是否为空或只包含空白字符。
func IsBlank(value string) bool {
	return strings.TrimSpace(value) == ""
}

// IsNotBlank 判断字符串是否包含至少一个非空白字符。
func IsNotBlank(value string) bool {
	return !IsBlank(value)
}

// TrimToEmpty 去除字符串首尾空白；输入为空白时返回空字符串。
func TrimToEmpty(value string) string {
	return strings.TrimSpace(value)
}

// NormalizeSpace 将连续空白字符压缩为单个空格，并去除首尾空白。
func NormalizeSpace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// Reverse 按统一码字符反转字符串，避免中文或表情按字节反转后乱码。
func Reverse(value string) string {
	runes := []rune(value)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}

	return string(runes)
}

// PadLeft 在左侧填充字符串，直到达到目标统一码字符长度；pad 为空时使用空格。
func PadLeft(value string, target int, pad string) string {
	return padString(value, target, pad, true)
}

// PadRight 在右侧填充字符串，直到达到目标统一码字符长度；pad 为空时使用空格。
func PadRight(value string, target int, pad string) string {
	return padString(value, target, pad, false)
}

// ContainsAny 判断字符串是否包含任意一个非空候选子串。
func ContainsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if needle != "" && strings.Contains(value, needle) {
			return true
		}
	}

	return false
}

// HasPrefixAny 判断字符串是否匹配任意一个非空前缀。
func HasPrefixAny(value string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if prefix != "" && strings.HasPrefix(value, prefix) {
			return true
		}
	}

	return false
}

// HasSuffixAny 判断字符串是否匹配任意一个非空后缀。
func HasSuffixAny(value string, suffixes ...string) bool {
	for _, suffix := range suffixes {
		if suffix != "" && strings.HasSuffix(value, suffix) {
			return true
		}
	}

	return false
}

// EqualsIgnoreCase 判断两个字符串是否大小写不敏感相等。
func EqualsIgnoreCase(left string, right string) bool {
	return strings.EqualFold(left, right)
}

// SplitAndTrim 按分隔符拆分字符串，并去除每段首尾空白；omitEmpty 为 true 时会忽略空段。
func SplitAndTrim(value string, separator string, omitEmpty bool) []string {
	parts := strings.Split(value, separator)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if omitEmpty && part == "" {
			continue
		}
		result = append(result, part)
	}

	return result
}

// JoinNonBlank 使用分隔符拼接所有非空白字符串，每个片段会先去除首尾空白。
func JoinNonBlank(separator string, values ...string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		parts = append(parts, value)
	}

	return strings.Join(parts, separator)
}

// DefaultIfBlank 在字符串为空白时返回默认值，否则返回原字符串。
func DefaultIfBlank(value string, fallback string) string {
	if IsBlank(value) {
		return fallback
	}

	return value
}

// FirstNonBlank 返回第一个非空白字符串；不存在时返回空字符串。
func FirstNonBlank(values ...string) string {
	for _, value := range values {
		if IsNotBlank(value) {
			return value
		}
	}

	return ""
}

// Before 返回第一次出现分隔符之前的内容；未找到分隔符时返回原字符串。
func Before(value string, separator string) string {
	if separator == "" {
		return ""
	}
	index := strings.Index(value, separator)
	if index < 0 {
		return value
	}

	return value[:index]
}

// After 返回第一次出现分隔符之后的内容；未找到分隔符时返回空字符串。
func After(value string, separator string) string {
	if separator == "" {
		return ""
	}
	index := strings.Index(value, separator)
	if index < 0 {
		return ""
	}

	return value[index+len(separator):]
}

// BeforeLast 返回最后一次出现分隔符之前的内容；未找到分隔符时返回原字符串。
func BeforeLast(value string, separator string) string {
	if separator == "" {
		return ""
	}
	index := strings.LastIndex(value, separator)
	if index < 0 {
		return value
	}

	return value[:index]
}

// AfterLast 返回最后一次出现分隔符之后的内容；未找到分隔符时返回空字符串。
func AfterLast(value string, separator string) string {
	if separator == "" {
		return ""
	}
	index := strings.LastIndex(value, separator)
	if index < 0 {
		return ""
	}

	return value[index+len(separator):]
}

// Between 返回左右边界之间的内容；找不到完整边界时第二个返回值为 false。
func Between(value string, left string, right string) (string, bool) {
	if left == "" || right == "" {
		return "", false
	}

	afterLeft := After(value, left)
	if afterLeft == "" && !strings.Contains(value, left) {
		return "", false
	}

	index := strings.Index(afterLeft, right)
	if index < 0 {
		return "", false
	}

	return afterLeft[:index], true
}

// RemoveAll 删除字符串中所有指定的非空子串。
func RemoveAll(value string, removes ...string) string {
	for _, item := range removes {
		if item == "" {
			continue
		}
		value = strings.ReplaceAll(value, item, "")
	}

	return value
}

// Mask 对字符串中间部分脱敏，prefix 和 suffix 表示保留的左右统一码字符数量。
func Mask(value string, prefix int, suffix int, mask string) string {
	runes := []rune(value)
	size := len(runes)
	if size == 0 {
		return ""
	}
	if prefix < 0 {
		prefix = 0
	}
	if suffix < 0 {
		suffix = 0
	}
	if mask == "" {
		mask = "*"
	}
	if prefix+suffix >= size {
		return value
	}

	maskedLength := size - prefix - suffix
	return string(runes[:prefix]) + repeatToRuneLength(mask, maskedLength) + string(runes[size-suffix:])
}

// ToSnake 将常见小驼峰或大驼峰字符串转换为蛇形命名。
func ToSnake(value string) string {
	return splitWords(value, "_")
}

// ToKebab 将常见小驼峰或大驼峰字符串转换为短横线命名。
func ToKebab(value string) string {
	return splitWords(value, "-")
}

// ToCamel 将蛇形命名、短横线命名或空格分隔字符串转换为小驼峰命名。
func ToCamel(value string) string {
	words := wordsFromSeparated(value)
	if len(words) == 0 {
		return ""
	}

	var builder strings.Builder
	builder.WriteString(strings.ToLower(words[0]))
	for _, word := range words[1:] {
		builder.WriteString(capitalize(word))
	}

	return builder.String()
}

// IsChineseRune 判断字符是否属于汉字。
func IsChineseRune(r rune) bool {
	return unicode.Is(unicode.Han, r)
}

// ContainsChinese 判断字符串是否包含至少一个汉字。
func ContainsChinese(value string) bool {
	for _, r := range value {
		if IsChineseRune(r) {
			return true
		}
	}

	return false
}

// padString 按统一码字符长度在字符串左侧或右侧填充内容。
func padString(value string, target int, pad string, left bool) string {
	current := RuneLength(value)
	if current >= target {
		return value
	}
	if pad == "" {
		pad = " "
	}

	padding := repeatToRuneLength(pad, target-current)
	if left {
		return padding + value
	}

	return value + padding
}

// repeatToRuneLength 重复字符串并截取到指定统一码字符长度。
func repeatToRuneLength(value string, length int) string {
	if length <= 0 {
		return ""
	}

	var builder strings.Builder
	for RuneLength(builder.String()) < length {
		builder.WriteString(value)
	}

	return Left(builder.String(), length)
}

// splitWords 将混合命名字符串拆分后按指定分隔符重新拼接。
func splitWords(value string, separator string) string {
	words := wordsFromMixed(value)
	if len(words) == 0 {
		return ""
	}

	return strings.Join(words, separator)
}

// wordsFromSeparated 将蛇形、短横线或空格分隔字符串拆成小写单词。
func wordsFromSeparated(value string) []string {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-' || unicode.IsSpace(r)
	})

	words := make([]string, 0, len(fields))
	for _, field := range fields {
		if field == "" {
			continue
		}
		words = append(words, strings.ToLower(field))
	}

	return words
}

// wordsFromMixed 将大小写混合、中文混排或分隔符混合的字符串拆成小写单词。
func wordsFromMixed(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	var words []string
	var current []rune
	var previous rune
	for _, r := range value {
		if r == '_' || r == '-' || unicode.IsSpace(r) {
			if len(current) > 0 {
				words = append(words, strings.ToLower(string(current)))
				current = nil
			}
			previous = 0
			continue
		}

		if len(current) > 0 && unicode.IsUpper(r) && (unicode.IsLower(previous) || unicode.IsDigit(previous) || IsChineseRune(previous)) {
			words = append(words, strings.ToLower(string(current)))
			current = nil
		}

		current = append(current, r)
		previous = r
	}
	if len(current) > 0 {
		words = append(words, strings.ToLower(string(current)))
	}

	return words
}

// capitalize 将单词转为首字母大写、其余字母小写。
func capitalize(value string) string {
	runes := []rune(strings.ToLower(value))
	if len(runes) == 0 {
		return ""
	}

	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// CreateOrderNo 生成订单号
// prefix 可传空串；no 传 0 表示随机
func CreateOrderNo(prefix string, no int) string {
	if no > 0 {
		no = no % 100000
	} else {
		no = rand.Intn(10000000) + 1 // [1,10 000 000]
	}

	t := time.Now()
	return fmt.Sprintf("%s%05d%02d%d%s",
		prefix,         // 前缀
		no,             // 5 位序号
		rand.Intn(100), // 2 位随机 [0,99]
		t.Second(),     // 秒（0-59）
		gstr.SubStr(fmt.Sprintf("%d", t.Unix()), -5), // 时间戳后 5 位
	)
}

// CreateYearRandomDigits 生成 2 位年份后缀 + 指定位数随机数字.
func CreateYearRandomDigits(digitCount int) string {
	if digitCount <= 0 {
		return time.Now().Format("06")
	}

	return time.Now().Format("06") + RandomDigits(digitCount)
}

// CreateYearRandomString 生成 2 位年份后缀 + 指定长度随机字符串.
func CreateYearRandomString(length int) string {
	if length <= 0 {
		return time.Now().Format("06")
	}

	return time.Now().Format("06") + RandomString(length)
}

// RandomDigits 生成指定长度的随机数字字符串，可用于验证码等场景.
func RandomDigits(digitCount int) string {
	if digitCount <= 0 {
		return ""
	}

	randomDigits := make([]byte, digitCount)
	for i := range randomDigits {
		randomDigits[i] = byte('0' + rand.Intn(10))
	}

	return string(randomDigits)
}

// RandomString 生成指定长度的随机字符串，包含大小写字母和数字.
func RandomString(length int) string {
	if length <= 0 {
		return ""
	}

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	randomString := make([]byte, length)
	for i := range randomString {
		randomString[i] = charset[rand.Intn(len(charset))]
	}

	return string(randomString)
}

// MaskMobile 手机号码脱敏，示例：138****5678。
func MaskMobile(mobile string) string {
	runes := []rune(mobile)
	if len(runes) <= 7 {
		return mobile
	}

	return string(runes[:3]) + "****" + string(runes[len(runes)-4:])
}

// MaskNickname 昵称脱敏，示例：李**。
func MaskNickname(nickname string) string {
	runes := []rune(nickname)
	if len(runes) == 0 {
		return ""
	}

	return string(runes[0]) + "**"
}

// Clean trims surrounding whitespace and removes HTML tags from user input.
func Clean(value string) string {
	clean := bluemonday.UGCPolicy().Sanitize(value)
	return strings.TrimSpace(clean)
}
