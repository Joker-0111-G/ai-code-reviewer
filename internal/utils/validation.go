package utils

import (
	"fmt"
	"github.com/go-playground/validator/v10"
)

// FormatValidationError 格式化 validator.ValidationErrors
// 为更易读的字符串。
func FormatValidationError(err error) string {
	if verr, ok := err.(validator.ValidationErrors); ok {
		// 我们只返回第一个错误以保持简单
		for _, f := range verr {
			return fmt.Sprintf("Field validation for '%s' failed on the '%s' tag", f.Field(), f.Tag())
		}
	}
	return "Invalid input data"
}
