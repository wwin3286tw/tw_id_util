// Package cli implements id-utils commands and compatibility entry points.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

func rootHelp(program string) string {
	text := fmt.Sprintf(`id-utils (idu)：識別碼工具組

可直接執行：
  %[1]s count --id '*1****6789'
  %[1]s mask --id A123456789

命令：
  generate    隨機產生或完整列舉台灣身分證字號
  check       驗證字號或查詢通配符符合結果
  count       直接計算符合規則的組合數
  mask        遮罩字號，預設保留末兩碼

查看選項：
  %[1]s --help
  %[1]s count --help
`, program)
	if strings.HasPrefix(program, "./bin/") || strings.HasPrefix(program, "bin/") {
		text += "\n建置與安裝：make 只建置至 bin/；make install 安裝至 ~/.local/bin。\n若要直接輸入 idu 或 id-utils，安裝目錄必須在 PATH 中。\n"
	}
	return text
}
func identityHelp(program string) string {
	return fmt.Sprintf(`identity 為舊版相容群組；一般操作可直接使用 %[1]s count 等命令。
使用方式：%[1]s identity <命令> [選項]

命令：
  generate    隨機產生或完整列舉符合規則的字號
  check       驗證字號或列出通配符符合結果
  count       直接計算符合規則的組合數
  mask        遮罩字號，預設保留末兩碼

範例：
  %[1]s identity count --id '*1****6789'
  %[1]s identity check --id A123456789

使用 %[1]s identity <命令> --help 查看選項。
`, program)
}

// commandName formats the invocation as a copyable shell command, including
// relative paths and paths with spaces. No global process state is changed.
func commandName(program string) string {
	if program == "" {
		return "id-utils"
	}
	for _, c := range program {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("/._-:", c)) {
			return "'" + strings.ReplaceAll(program, "'", "'\\''") + "'"
		}
	}
	return program
}

func helpArg(s string) bool { return s == "-h" || s == "-help" || s == "--help" }

// Run routes the unified CLI. Errors never echo an unknown command's input.
func Run(args []string, stdout, stderr io.Writer) error {
	return RunAs("id-utils", args, stdout, stderr)
}

// RunAs uses the actual executable invocation in copyable help and errors.
func RunAs(program string, args []string, stdout, stderr io.Writer) error {
	program = commandName(program)
	return runAs(program, args, stdout, stderr)
}

func runAs(program string, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		_, err := io.WriteString(stdout, rootHelp(program))
		return err
	}
	if args[0] == "help" {
		return runAs(program, append(append([]string(nil), args[1:]...), "--help"), stdout, stderr)
	}
	if helpArg(args[0]) {
		if len(args) != 1 {
			return fmt.Errorf("說明選項不接受其他參數")
		}
		if _, err := io.WriteString(stderr, rootHelp(program)); err != nil {
			return err
		}
		return flag.ErrHelp
	}
	if args[0] == "identity" {
		// Compatibility group for previously published commands.
		if len(args) == 1 {
			_, err := io.WriteString(stdout, identityHelp(program))
			return err
		}
		if helpArg(args[1]) {
			if len(args) != 2 {
				return fmt.Errorf("說明選項不接受其他參數")
			}
			if _, err := io.WriteString(stderr, identityHelp(program)); err != nil {
				return err
			}
			return flag.ErrHelp
		}
		return dispatch(program+" identity", args[1], args[2:], stdout, stderr)
	}
	switch args[0] {
	case "id-utils", "idu", "id-util", "./bin/idu", "./bin/id-utils":
		return fmt.Errorf("不需要再輸入執行檔名稱。請直接執行：\n  %s --help", program)
	}
	return dispatch(program, args[0], args[1:], stdout, stderr)
}

func dispatch(program, command string, args []string, stdout, stderr io.Writer) error {
	switch command {
	case "generate":
		return runGenerate(args, stdout, stderr, program+" generate")
	case "check":
		return runQuery(args, stdout, stderr, false, program+" check")
	case "count":
		return runQuery(args, stdout, stderr, true, program+" count")
	case "mask":
		return runMask(args, stdout, stderr, program+" mask")
	default:
		return fmt.Errorf("未知的命令。請執行：%s --help", program)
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

func commandHelp(fs *flag.FlagSet, name, example string) {
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "使用方式：%s [選項]\n\n範例：\n  %s %s\n\n選項：\n", name, name, example)
		fs.PrintDefaults()
	}
}
