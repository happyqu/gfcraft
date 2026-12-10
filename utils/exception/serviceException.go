package exception

import "fmt"

type ServiceException struct {
	code    int
	message string
	detail  any
}

// 实现 error 接口
func (c *ServiceException) Error() string {
	return fmt.Sprintf("code: %d, message: %s", c.code, c.message)
}

// 实现 gcode.Code 接口
func (c *ServiceException) Code() int {
	return c.code
}

func (c *ServiceException) Message() string {
	return c.message
}

func (c *ServiceException) Detail() any {
	return c.detail
}

func Error(msg string, code ...int) error {
	c := 50000
	if len(code) > 0 {
		c = code[0]
	}
	return &ServiceException{
		code:    c,
		message: msg,
	}
}
