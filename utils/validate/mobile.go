package validate

import "regexp"

var mobileReg = regexp.MustCompile(`^1[3-9]\d{9}$`)

// IsMobile 判断是否为中国大陆手机号。
func IsMobile(mobile string) bool {
	return mobileReg.MatchString(mobile)
}

// IsVirtualMobile 判断是否为虚拟运营商手机号。
func IsVirtualMobile(mobile string) bool {
	if !IsMobile(mobile) {
		return false
	}

	switch mobile[:3] {
	case "162", "165", "167", "170", "171":
		return true
	default:
		return false
	}
}
