package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("id_guess", flag.ContinueOnError)
	fs.SetOutput(stderr)
	id := fs.String("id", "", "驗證字號或含 * 的十碼樣式")
	file := fs.String("id_file", "", "讀取 .txt 或 .zip（內含 ids.txt）")
	success := fs.Bool("only_success", false, "只顯示成功結果")
	fail := fs.Bool("only_fail", false, "只顯示失敗結果；與 only_success 並用時優先")
	status := fs.Bool("show_status", true, "顯示驗證成功／失敗字樣")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("不接受位置參數；含 * 的樣式請用引號包住")
	}
	if (*id == "") == (*file == "") {
		return fmt.Errorf("請指定 -id 或 -id_file，兩者擇一")
	}
	out := bufio.NewWriter(stdout)
	print := func(s string, valid bool) error {
		if (*fail && valid) || (*success && !*fail && !valid) {
			return nil
		}
		var err error
		if *status {
			label := "驗證失敗"
			if valid {
				label = "驗證成功"
			}
			_, err = fmt.Fprintf(out, "%s => %s\n", s, label)
		} else {
			_, err = fmt.Fprintln(out, s)
		}
		return err
	}
	visit := func(s string) error {
		if !strings.Contains(s, "*") {
			return print(s, identity.Valid(s))
		}
		found := false
		err := identity.Match(s, func(candidate string) error { found = true; return print(candidate, true) })
		if err != nil {
			return err
		}
		if !found {
			return print(s, false)
		}
		return nil
	}
	var err error
	if *id != "" {
		err = visit(*id)
	} else {
		err = idfile.Read(*file, visit)
	}
	flushErr := out.Flush()
	if err != nil {
		return err
	}
	return flushErr
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
