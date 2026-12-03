// Package cli implements id-utils commands and compatibility entry points.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

const rootHelp = `id-utils (idu)：識別碼工具組
使用方式：id-utils identity <命令> [選項]

功能群組：
  identity    台灣國民身分證字號

使用 id-utils identity --help 查看子命令。
`
const identityHelp = `使用方式：id-utils identity <命令> [選項]

命令：
  generate    隨機產生或完整列舉符合規則的字號
  check       驗證字號或列出通配符符合結果
  count       直接計算符合規則的組合數
  mask        遮罩字號，預設保留末兩碼

使用 id-utils identity <命令> --help 查看選項。
`

func helpArg(s string) bool { return s == "-h" || s == "-help" || s == "--help" }

// Run routes the unified CLI. Errors never echo an unknown command's input.
func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		_, err := io.WriteString(stdout, rootHelp)
		return err
	}
	if args[0] == "help" {
		return Run(append(append([]string(nil), args[1:]...), "--help"), stdout, stderr)
	}
	if helpArg(args[0]) {
		if len(args) != 1 {
			return fmt.Errorf("說明選項不接受其他參數")
		}
		if _, err := io.WriteString(stderr, rootHelp); err != nil {
			return err
		}
		return flag.ErrHelp
	}
	if args[0] != "identity" {
		return fmt.Errorf("未知的功能群組，請使用 id-utils --help")
	}
	if len(args) == 1 {
		_, err := io.WriteString(stdout, identityHelp)
		return err
	}
	if helpArg(args[1]) {
		if len(args) != 2 {
			return fmt.Errorf("說明選項不接受其他參數")
		}
		if _, err := io.WriteString(stderr, identityHelp); err != nil {
			return err
		}
		return flag.ErrHelp
	}
	switch args[1] {
	case "generate":
		return RunGenerate(args[2:], stdout, stderr)
	case "check":
		return RunCheck(args[2:], stdout, stderr)
	case "count":
		return RunCount(args[2:], stdout, stderr)
	case "mask":
		return RunMask(args[2:], stdout, stderr)
	default:
		return fmt.Errorf("未知的 identity 命令，請使用 id-utils identity --help")
	}
}

// ExitCode maps help to success and processing/usage errors to failure.
func ExitCode(err error, stderr io.Writer) int {
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return 0
	}
	fmt.Fprintln(stderr, err)
	return 1
}
