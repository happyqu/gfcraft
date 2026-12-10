package validate

import "testing"

func TestIsPasswordComplex(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "valid password", password: "Abc123!@", want: true},
		{name: "too short", password: "Ab1!", want: false},
		{name: "missing upper", password: "abc123!@", want: false},
		{name: "missing lower", password: "ABC123!@", want: false},
		{name: "missing number", password: "Abcdef!@", want: false},
		{name: "missing special", password: "Abc12345", want: false},
		{name: "contains chinese", password: "Abc123!中文", want: false},
		{name: "contains space", password: "Abc123! ", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPasswordComplex(tt.password); got != tt.want {
				t.Fatalf("IsPasswordComplex(%q) = %v, want %v", tt.password, got, tt.want)
			}
		})
	}
}

func TestCheckPasswordComplexityWithRule(t *testing.T) {
	tests := []struct {
		name     string
		password string
		rule     PasswordComplexityRule
		want     bool
	}{
		{
			name:     "custom six length rule",
			password: "Abc1!2",
			rule: PasswordComplexityRule{
				MinLength:      6,
				MaxLength:      100,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: true,
			},
			want: true,
		},
		{
			name:     "max unlimited",
			password: "Abc123!@Abc123!@",
			rule: PasswordComplexityRule{
				MinLength:      8,
				MaxLength:      -1,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: true,
			},
			want: true,
		},
		{
			name:     "reject chinese",
			password: "Ab1!中文",
			rule: PasswordComplexityRule{
				MinLength:      8,
				MaxLength:      100,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: true,
			},
			want: false,
		},
		{
			name:     "only require length and number",
			password: "123456",
			rule: PasswordComplexityRule{
				MinLength:     6,
				MaxLength:     6,
				RequireNumber: true,
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reasons := CheckPasswordComplexityWithRule(tt.password, tt.rule)
			if got != tt.want {
				t.Fatalf("CheckPasswordComplexityWithRule(%q) = %v, reasons %#v, want %v",
					tt.password, got, reasons, tt.want)
			}
		})
	}
}

func TestCheckPasswordComplexityReasons(t *testing.T) {
	ok, reasons := CheckPasswordComplexity("abc")
	if ok {
		t.Fatal("CheckPasswordComplexity(\"abc\") = true, want false")
	}
	if len(reasons) == 0 {
		t.Fatal("CheckPasswordComplexity(\"abc\") returned no reasons")
	}
}
