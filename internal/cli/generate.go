package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
	"github.com/wwin3286tw/tw_id_util/internal/report"
)

func RunGenerate(args []string, stdout, stderr io.Writer) error {
	return runGenerate(args, stdout, stderr, "id-utils generate")
}

func runGenerate(args []string, stdout, stderr io.Writer, name string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	commandHelp(fs, name,
		"產生符合台灣國民身分證格式與檢查碼的字號，供測試資料使用。\n預設隨機產生 10 筆（可能重複）；--all 依序列舉全部組合，不重複。\n每行輸出一筆，可儲存為 TXT／ZIP；符合規則不代表已實際核發。",
		"--count 10 --output ids.zip")
	fs.SetOutput(stderr)
	count := fs.Int("count", 10, "隨機產生筆數（可能重複）")
	all := fs.Bool("all", false, "依序列舉所有符合規則的組合")
	letter := fs.String("letter", "", "限定首碼 A–Z")
	gender := fs.Int("gender", 0, "限定第二碼 1 或 2；0 表示全部")
	output := fs.String("output", "", "輸出 .txt 或 .zip；省略則輸出終端")
	progress := fs.Bool("progress", false, "每秒將進度寫入 stderr")
	summary := fs.Bool("summary", false, "完成後將統計摘要寫入 stderr")
	if err := fs.Parse(args); err != nil {
		return err
	}
	explicitCount := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "count" {
			explicitCount = true
		}
	})
	if fs.NArg() != 0 {
		return fmt.Errorf("不接受位置參數")
	}
	if *all && explicitCount {
		return fmt.Errorf("-all 與 -count 不可同時使用")
	}
	if *count < 0 {
		return fmt.Errorf("-count 不可為負數")
	}
	if *gender < 0 || *gender > 2 {
		return fmt.Errorf("-gender 須為 0、1 或 2")
	}
	var l byte
	if *letter != "" {
		if len(*letter) != 1 || (*letter)[0] < 'A' || (*letter)[0] > 'Z' {
			return fmt.Errorf("-letter 須為單一大寫字母 A–Z")
		}
		l = (*letter)[0]
	}
	total := uint64(*count)
	if *all {
		total = 520000000
		if l != 0 {
			total /= 26
		}
		if *gender != 0 {
			total /= 2
		}
	}
	stats := report.New(stderr, true, *progress, *summary, total)
	err := idfile.Write(*output, stdout, func(w io.Writer) error {
		emit := func(id string) error {
			_, err := fmt.Fprintln(w, id)
			if err == nil {
				stats.Add(report.Stats{Generated: 1, Output: 1})
			}
			return err
		}
		if *all {
			pattern := []byte("**********")
			if l != 0 {
				pattern[0] = l
			}
			if *gender != 0 {
				pattern[1] = byte(*gender) + '0'
			}
			return identity.Match(string(pattern), emit)
		}
		for i := 0; i < *count; i++ {
			if err := emit(identity.Random(l, *gender)); err != nil {
				return err
			}
		}
		return nil
	})
	return stats.Finish(err)
}
