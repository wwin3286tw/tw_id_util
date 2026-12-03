package identity

import (
	"fmt"
	"strings"
)

// Mask reveals at most four trailing digits of a checksum-valid ID.
// Errors intentionally never include the original input.
func Mask(id string, keepLast int) (string, error) {
	if keepLast < 0 || keepLast > 4 {
		return "", fmt.Errorf("保留末碼數須為 0–4")
	}
	if !Valid(id) {
		return "", fmt.Errorf("字號格式或檢查碼錯誤")
	}
	return strings.Repeat("*", 10-keepLast) + id[10-keepLast:], nil
}
