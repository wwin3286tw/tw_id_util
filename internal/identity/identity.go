// Package identity implements format and checksum rules for Taiwan national IDs.
package identity

import (
	"fmt"
	"math/rand"
)

var locations = [...]int{10, 11, 12, 13, 14, 15, 16, 17, 34, 18, 19, 20, 21, 22, 35, 23, 24, 25, 26, 27, 28, 29, 32, 30, 31, 33}

// CheckDigit returns the final digit for a nine-character prefix.
func CheckDigit(prefix string) (byte, error) {
	if len(prefix) != 9 || prefix[0] < 'A' || prefix[0] > 'Z' || (prefix[1] != '1' && prefix[1] != '2') {
		return 0, fmt.Errorf("前九碼格式錯誤")
	}
	v := locations[prefix[0]-'A']
	sum := v/10 + (v%10)*9
	for i := 1; i < 9; i++ {
		if prefix[i] < '0' || prefix[i] > '9' {
			return 0, fmt.Errorf("前九碼必須為英文字母、性別碼及七碼數字")
		}
		sum += int(prefix[i]-'0') * (9 - i)
	}
	return byte((10-sum%10)%10) + '0', nil
}

func Valid(id string) bool {
	if len(id) != 10 {
		return false
	}
	d, err := CheckDigit(id[:9])
	return err == nil && id[9] == d
}

// Random generates a checksum-valid ID. Zero-valued filters mean unrestricted.
// Callers must validate filters before calling.
func Random(letter byte, gender int) string {
	var id [10]byte
	if letter == 0 {
		letter = 'A' + byte(rand.Intn(26))
	}
	if gender == 0 {
		gender = 1 + rand.Intn(2)
	}
	id[0], id[1] = letter, byte(gender)+'0'
	for i := 2; i < 9; i++ {
		id[i] = '0' + byte(rand.Intn(10))
	}
	id[9], _ = CheckDigit(string(id[:9]))
	return string(id[:])
}

// Match streams all valid IDs matching a ten-character pattern. '*' matches
// the alphabet at position zero and digits elsewhere. Callback errors stop work.
func Match(pattern string, emit func(string) error) error {
	return MatchWithProgress(pattern, emit, nil)
}

// MatchWithProgress calls examined once for each nine-character prefix checked,
// including candidates excluded by a fixed final digit. It never buffers results.
func MatchWithProgress(pattern string, emit func(string) error, examined func()) error {
	if err := validatePattern(pattern); err != nil {
		return err
	}
	id := []byte(pattern)
	var walk func(int) error
	walk = func(i int) error {
		if i == 9 {
			d, _ := CheckDigit(string(id[:9]))
			if examined != nil {
				examined()
			}
			if pattern[9] != '*' && pattern[9] != d {
				return nil
			}
			id[9] = d
			return emit(string(id))
		}
		if pattern[i] != '*' {
			return walk(i + 1)
		}
		lo, hi := byte('0'), byte('9')
		if i == 0 {
			lo, hi = 'A', 'Z'
		} else if i == 1 {
			lo, hi = '1', '2'
		}
		for c := lo; c <= hi; c++ {
			id[i] = c
			if err := walk(i + 1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(0)
}

func validatePattern(pattern string) error {
	if len(pattern) != 10 {
		return fmt.Errorf("字號或樣式必須為十碼")
	}
	for i := 0; i < 10; i++ {
		c := pattern[i]
		if c == '*' {
			continue
		}
		if i == 0 {
			if c < 'A' || c > 'Z' {
				return fmt.Errorf("首碼須為 A–Z 或 *")
			}
		} else if i == 1 {
			if c != '1' && c != '2' {
				return fmt.Errorf("第二碼須為 1、2 或 *")
			}
		} else if c < '0' || c > '9' {
			return fmt.Errorf("數字位置須為 0–9 或 *")
		}
	}
	return nil
}
