package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
	"github.com/wwin3286tw/tw_id_util/internal/report"
)

func RunCheck(args []string, stdout, stderr io.Writer) error {
	return runQuery(args, stdout, stderr, false, "id-utils check")
}

// RunCount counts valid IDs without enumerating them.
func RunCount(args []string, stdout, stderr io.Writer) error {
	return runQuery(args, stdout, stderr, true, "id-utils count")
}

func runQuery(args []string, stdout, stderr io.Writer, countMode bool, name string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	example := "--id A123456789"
	description := "驗證台灣國民身分證字號的格式與檢查碼，或查詢含 * 樣式的符合結果。\n完整字號顯示驗證成功／失敗；含 * 時逐筆列出符合規則的字號。\n支援單筆或 TXT／ZIP 批次處理；驗證成功不代表字號已實際核發。"
	if countMode {
		example = "--id '*1****6789'"
		description = "以數學方式計算指定樣式下，符合規則且不重複的完整字號數，不展開候選。\n支援單筆或 TXT／ZIP 批次處理，每筆輸入輸出一行純數字。\n計算的是符合規則的可能數，不是已核發人數或安全評分。"
	}
	commandHelp(fs, name, description, example)
	fs.SetOutput(stderr)
	id := fs.String("id", "", "驗證字號或含 * 的十碼樣式")
	file := fs.String("id_file", "", "讀取 .txt 或 .zip（內含 ids.txt）")
	countOnly, success, fail, status := countMode, false, false, true
	if !countMode {
		fs.BoolVar(&countOnly, "count_only", false, "相容選項；建議改用 count")
		fs.BoolVar(&success, "only_success", false, "只顯示成功結果")
		fs.BoolVar(&fail, "only_fail", false, "只顯示失敗結果；與 only_success 並用時優先")
		fs.BoolVar(&status, "show_status", true, "顯示驗證成功／失敗字樣")
	}
	progress := fs.Bool("progress", false, "每秒將進度寫入 stderr")
	summary := fs.Bool("summary", false, "完成後將統計摘要寫入 stderr")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("不接受位置參數；含 * 的樣式請用引號包住")
	}
	if (*id == "") == (*file == "") {
		return fmt.Errorf("請指定 -id 或 -id_file，兩者擇一")
	}
	if countOnly && (success || fail) {
		return fmt.Errorf("-count_only 不可與 -only_success 或 -only_fail 同時使用")
	}
	stats := report.New(stderr, false, *progress, *summary, 0)
	out := bufio.NewWriter(stdout)
	print := func(s string, valid bool) error {
		if (fail && valid) || (success && !fail && !valid) {
			return nil
		}
		var err error
		if status {
			label := "驗證失敗"
			if valid {
				label = "驗證成功"
			}
			_, err = fmt.Fprintf(out, "%s => %s\n", s, label)
		} else {
			_, err = fmt.Fprintln(out, s)
		}
		if err == nil {
			stats.Add(report.Stats{Output: 1})
		}
		return err
	}
	visit := func(s string) error {
		stats.Add(report.Stats{Inputs: 1})
		if countOnly {
			wildcard := strings.Contains(s, "*")
			if wildcard {
				stats.Add(report.Stats{Patterns: 1})
			}
			n, err := identity.Count(s)
			if err != nil {
				return err
			}
			if wildcard {
				stats.Add(report.Stats{Matches: n})
				if n > 0 {
					stats.Add(report.Stats{Matched: 1})
				} else {
					stats.Add(report.Stats{Unmatched: 1})
				}
			} else if n > 0 {
				stats.Add(report.Stats{Valid: 1})
			} else {
				stats.Add(report.Stats{Invalid: 1})
			}
			_, err = fmt.Fprintln(out, n)
			if err == nil {
				stats.Add(report.Stats{Output: 1})
			}
			return err
		}
		if !strings.Contains(s, "*") {
			valid := identity.Valid(s)
			if valid {
				stats.Add(report.Stats{Valid: 1})
			} else {
				stats.Add(report.Stats{Invalid: 1})
			}
			return print(s, valid)
		}
		stats.Add(report.Stats{Patterns: 1})
		found := false
		err := identity.MatchWithProgress(s, func(candidate string) error {
			found = true
			stats.Add(report.Stats{Matches: 1})
			return print(candidate, true)
		}, func() { stats.Add(report.Stats{Candidates: 1}) })
		if err != nil {
			return err
		}
		if !found {
			stats.Add(report.Stats{Unmatched: 1})
			return print(s, false)
		}
		stats.Add(report.Stats{Matched: 1})
		return nil
	}
	var err error
	if *id != "" {
		err = visit(*id)
	} else {
		err = idfile.Read(*file, visit)
	}
	flushErr := out.Flush()
	return stats.Finish(errors.Join(err, flushErr))
}
