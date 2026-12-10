package strutil

import "testing"

func TestLength(t *testing.T) {
	tests := []struct {
		name              string
		value             string
		chineseCharLength int
		wantBytes         int
		wantRunes         int
		wantString        int
	}{
		{name: "empty", value: "", chineseCharLength: ChineseCharLengthOne, wantBytes: 0, wantRunes: 0, wantString: 0},
		{name: "ascii", value: "abc123", chineseCharLength: ChineseCharLengthOne, wantBytes: 6, wantRunes: 6, wantString: 6},
		{name: "chinese as one", value: "中文", chineseCharLength: ChineseCharLengthOne, wantBytes: 6, wantRunes: 2, wantString: 2},
		{name: "chinese as two", value: "中文", chineseCharLength: ChineseCharLengthTwo, wantBytes: 6, wantRunes: 2, wantString: 4},
		{name: "mixed", value: "Go语言🙂", chineseCharLength: ChineseCharLengthTwo, wantBytes: 12, wantRunes: 5, wantString: 7},
		{name: "invalid chinese length defaults to one", value: "Go语言", chineseCharLength: 0, wantBytes: 8, wantRunes: 4, wantString: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ByteLength(tt.value); got != tt.wantBytes {
				t.Fatalf("ByteLength(%q) = %d, want %d", tt.value, got, tt.wantBytes)
			}
			if got := RuneLength(tt.value); got != tt.wantRunes {
				t.Fatalf("RuneLength(%q) = %d, want %d", tt.value, got, tt.wantRunes)
			}
			if got := StringLength(tt.value, tt.chineseCharLength); got != tt.wantString {
				t.Fatalf("StringLength(%q, %d) = %d, want %d", tt.value, tt.chineseCharLength, got, tt.wantString)
			}
		})
	}
}

func TestIsStringLength(t *testing.T) {
	tests := []struct {
		name              string
		value             string
		min               int
		max               int
		chineseCharLength int
		want              bool
	}{
		{name: "within range", value: "abc中文", min: 1, max: 5, chineseCharLength: ChineseCharLengthOne, want: true},
		{name: "too long when chinese as two", value: "abc中文", min: 1, max: 5, chineseCharLength: ChineseCharLengthTwo, want: false},
		{name: "too short", value: "ab", min: 3, max: 5, chineseCharLength: ChineseCharLengthOne, want: false},
		{name: "max unlimited", value: "abc中文", min: 1, max: -1, chineseCharLength: ChineseCharLengthTwo, want: true},
		{name: "empty allowed", value: "", min: 0, max: 0, chineseCharLength: ChineseCharLengthOne, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsStringLength(tt.value, tt.min, tt.max, tt.chineseCharLength)
			if got != tt.want {
				t.Fatalf("IsStringLength(%q, %d, %d, %d) = %v, want %v",
					tt.value, tt.min, tt.max, tt.chineseCharLength, got, tt.want)
			}
		})
	}
}

func TestSubstrLeftRight(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		start  int
		length int
		want   string
	}{
		{name: "ascii", value: "abcdef", start: 1, length: 3, want: "bcd"},
		{name: "chinese", value: "你好世界", start: 1, length: 2, want: "好世"},
		{name: "emoji", value: "a🙂中文", start: 1, length: 2, want: "🙂中"},
		{name: "negative start", value: "你好世界", start: -2, length: 2, want: "世界"},
		{name: "start before zero", value: "abc", start: -10, length: 2, want: "ab"},
		{name: "start overflow", value: "abc", start: 4, length: 2, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Substr(tt.value, tt.start, tt.length); got != tt.want {
				t.Fatalf("Substr(%q, %d, %d) = %q, want %q", tt.value, tt.start, tt.length, got, tt.want)
			}
		})
	}

	if got := Left("你好世界", 2); got != "你好" {
		t.Fatalf("Left() = %q, want %q", got, "你好")
	}
	if got := Right("你好世界", 2); got != "世界" {
		t.Fatalf("Right() = %q, want %q", got, "世界")
	}
}

func TestCutByLengthAndTruncate(t *testing.T) {
	if got := CutByLength("abc中文", 5, ChineseCharLengthTwo); got != "abc中" {
		t.Fatalf("CutByLength() = %q, want %q", got, "abc中")
	}
	if got := CutByLength("abc中文", 4, ChineseCharLengthTwo); got != "abc" {
		t.Fatalf("CutByLength() = %q, want %q", got, "abc")
	}
	if got := Truncate("abc中文def", 7, "...", ChineseCharLengthTwo); got != "abc..." {
		t.Fatalf("Truncate() = %q, want %q", got, "abc...")
	}
	if got := Truncate("abc中文def", 8, "...", ChineseCharLengthTwo); got != "abc中..." {
		t.Fatalf("Truncate() = %q, want %q", got, "abc中...")
	}
	if got := Truncate("中文", 2, "...", ChineseCharLengthTwo); got != ".." {
		t.Fatalf("Truncate() = %q, want %q", got, "..")
	}
}

func TestBlankReversePadAndContains(t *testing.T) {
	if !IsBlank(" \t\n") {
		t.Fatal("IsBlank should treat whitespace as blank")
	}
	if IsBlank(" 中 ") {
		t.Fatal("IsBlank should detect non-whitespace runes")
	}
	if got := DefaultIfBlank(" ", "fallback"); got != "fallback" {
		t.Fatalf("DefaultIfBlank() = %q, want %q", got, "fallback")
	}
	if got := Reverse("ab中文🙂"); got != "🙂文中ba" {
		t.Fatalf("Reverse() = %q, want %q", got, "🙂文中ba")
	}
	if got := PadLeft("中", 3, "0"); got != "00中" {
		t.Fatalf("PadLeft() = %q, want %q", got, "00中")
	}
	if got := PadRight("中", 4, "ab"); got != "中aba" {
		t.Fatalf("PadRight() = %q, want %q", got, "中aba")
	}
	if !ContainsAny("hello中文", "abc", "中文") {
		t.Fatal("ContainsAny should match one of the needles")
	}
	if ContainsAny("hello", "", "中文") {
		t.Fatal("ContainsAny should ignore empty needles and miss unmatched text")
	}
	if got := TrimToEmpty("  中文  "); got != "中文" {
		t.Fatalf("TrimToEmpty() = %q, want %q", got, "中文")
	}
	if got := NormalizeSpace("  a\t b\n中文  "); got != "a b 中文" {
		t.Fatalf("NormalizeSpace() = %q, want %q", got, "a b 中文")
	}
	if !HasPrefixAny("admin:user", "api:", "admin:") {
		t.Fatal("HasPrefixAny should match one prefix")
	}
	if HasPrefixAny("admin:user", "", "api:") {
		t.Fatal("HasPrefixAny should ignore empty prefixes and miss unmatched text")
	}
	if !HasSuffixAny("avatar.png", ".jpg", ".png") {
		t.Fatal("HasSuffixAny should match one suffix")
	}
	if HasSuffixAny("avatar.png", "", ".jpg") {
		t.Fatal("HasSuffixAny should ignore empty suffixes and miss unmatched text")
	}
	if !EqualsIgnoreCase("Go语言", "go语言") {
		t.Fatal("EqualsIgnoreCase should ignore case")
	}
}

func TestSplitJoinAndFirstNonBlank(t *testing.T) {
	items := SplitAndTrim(" a, 中文 ,,b ", ",", true)
	wantItems := []string{"a", "中文", "b"}
	if len(items) != len(wantItems) {
		t.Fatalf("SplitAndTrim() length = %d, want %d", len(items), len(wantItems))
	}
	for i := range wantItems {
		if items[i] != wantItems[i] {
			t.Fatalf("SplitAndTrim()[%d] = %q, want %q", i, items[i], wantItems[i])
		}
	}

	items = SplitAndTrim(" a, ,b ", ",", false)
	wantItems = []string{"a", "", "b"}
	if len(items) != len(wantItems) {
		t.Fatalf("SplitAndTrim() length = %d, want %d", len(items), len(wantItems))
	}
	for i := range wantItems {
		if items[i] != wantItems[i] {
			t.Fatalf("SplitAndTrim()[%d] = %q, want %q", i, items[i], wantItems[i])
		}
	}

	if got := JoinNonBlank("/", " api ", "", " user ", " \t "); got != "api/user" {
		t.Fatalf("JoinNonBlank() = %q, want %q", got, "api/user")
	}
	if got := FirstNonBlank("", " \t", "中文", "next"); got != "中文" {
		t.Fatalf("FirstNonBlank() = %q, want %q", got, "中文")
	}
	if got := FirstNonBlank("", " "); got != "" {
		t.Fatalf("FirstNonBlank() = %q, want empty", got)
	}
}

func TestBeforeAfterBetweenRemoveAndMask(t *testing.T) {
	value := "模块:用户:详情"
	if got := Before(value, ":"); got != "模块" {
		t.Fatalf("Before() = %q, want %q", got, "模块")
	}
	if got := After(value, ":"); got != "用户:详情" {
		t.Fatalf("After() = %q, want %q", got, "用户:详情")
	}
	if got := BeforeLast(value, ":"); got != "模块:用户" {
		t.Fatalf("BeforeLast() = %q, want %q", got, "模块:用户")
	}
	if got := AfterLast(value, ":"); got != "详情" {
		t.Fatalf("AfterLast() = %q, want %q", got, "详情")
	}
	if got := Before(value, "/"); got != value {
		t.Fatalf("Before() = %q, want %q", got, value)
	}
	if got := After(value, "/"); got != "" {
		t.Fatalf("After() = %q, want empty", got)
	}

	if got, ok := Between("Hello [中文] end", "[", "]"); !ok || got != "中文" {
		t.Fatalf("Between() = %q, %v; want %q, true", got, ok, "中文")
	}
	if got, ok := Between("Hello [中文 end", "[", "]"); ok || got != "" {
		t.Fatalf("Between() = %q, %v; want empty, false", got, ok)
	}

	if got := RemoveAll("a-b_中文", "-", "_"); got != "ab中文" {
		t.Fatalf("RemoveAll() = %q, want %q", got, "ab中文")
	}
	if got := Mask("13800138000", 3, 4, "*"); got != "138****8000" {
		t.Fatalf("Mask() = %q, want %q", got, "138****8000")
	}
	if got := Mask("用户张三", 1, 1, "#"); got != "用##三" {
		t.Fatalf("Mask() = %q, want %q", got, "用##三")
	}
	if got := Mask("ab", 1, 1, "*"); got != "ab" {
		t.Fatalf("Mask() = %q, want %q", got, "ab")
	}
}

func TestCaseConverters(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		wantSnake string
		wantKebab string
		wantCamel string
	}{
		{name: "camel", value: "helloWorld", wantSnake: "hello_world", wantKebab: "hello-world", wantCamel: "helloworld"},
		{name: "pascal", value: "UserName2", wantSnake: "user_name2", wantKebab: "user-name2", wantCamel: "username2"},
		{name: "separated", value: "hello_world-name", wantSnake: "hello_world_name", wantKebab: "hello-world-name", wantCamel: "helloWorldName"},
		{name: "chinese", value: "用户Name", wantSnake: "用户_name", wantKebab: "用户-name", wantCamel: "用户name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToSnake(tt.value); got != tt.wantSnake {
				t.Fatalf("ToSnake(%q) = %q, want %q", tt.value, got, tt.wantSnake)
			}
			if got := ToKebab(tt.value); got != tt.wantKebab {
				t.Fatalf("ToKebab(%q) = %q, want %q", tt.value, got, tt.wantKebab)
			}
			if got := ToCamel(tt.value); got != tt.wantCamel {
				t.Fatalf("ToCamel(%q) = %q, want %q", tt.value, got, tt.wantCamel)
			}
		})
	}
}

func TestChineseHelpers(t *testing.T) {
	if !ContainsChinese("hello中文") {
		t.Fatal("ContainsChinese should report true")
	}
	if ContainsChinese("hello") {
		t.Fatal("ContainsChinese should report false")
	}
	if !IsChineseRune('中') {
		t.Fatal("IsChineseRune should report true")
	}
}
