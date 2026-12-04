package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	bench "github.com/wwin3286tw/tw_id_util/internal/benchmark"
)

func runBenchmark(args []string, stdout, stderr io.Writer, name string) error {
	c := bench.DefaultConfig()
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	commandHelp(fs, name, "比較身分證產生、驗證、計數、遮罩與 TXT／ZIP 讀寫的效能。\n預設 quick 只測 CPU；--mode all 包含磁碟與完整流程。\nworkers 是 goroutine 工作數；預設各組總筆數相同。\n--min_duration 可持續跑 CPU 工作，依實際工作量比較，不保證 CPU 使用率 100%。\n測試檔預設自動清理，--keep_files 才保留最後一輪；強制終止可能留下檔案。", "--mode verify --workers 1,2,4 --records 100000 --repeat 5")
	fs.StringVar(&c.Mode, "mode", c.Mode, "quick/generate/verify/count/mask/disk/read/pipeline/all")
	fs.DurationVar(&c.MinDuration, "min_duration", 0, "每組每輪 CPU 工作至少執行多久（0–10m，例如 1s）；僅 CPU 模式")
	fs.BoolVar(&c.Baseline, "baseline", c.Baseline, "自動加入單 worker 基準；false 時只跑指定 workers")
	fs.IntVar(&c.Records, "records", c.Records, "每組筆數／查詢數；min_duration 模式為循環資料集大小（1–1000000）")
	workers := fs.String("workers", "1", "worker 清單，如 1,2,4,8 或 auto；baseline=true 時自動加入 1 作基準")
	fs.IntVar(&c.Repeat, "repeat", c.Repeat, "正式量測次數（1–20）")
	fs.IntVar(&c.Warmup, "warmup", c.Warmup, "暖身次數（0–5）")
	fs.StringVar(&c.Format, "format", c.Format, "檔案格式：txt/zip/both")
	fs.StringVar(&c.Layout, "layout", c.Layout, "disk/read：single 或 sharded")
	fs.StringVar(&c.Sync, "sync", c.Sync, "disk/pipeline：off 或 end（同步檔案，不同步目錄）")
	fs.StringVar(&c.Dir, "dir", "", "測試資料的父目錄；預設 OS 暫存目錄")
	fs.StringVar(&c.VerifyCase, "verify_case", c.VerifyCase, "verify 資料：mixed/valid/checksum/format")
	fs.BoolVar(&c.KeepFiles, "keep_files", false, "成功後保留各案例最後一輪檔案")
	reportFormat := fs.String("report", "text", "報告格式：text/json")
	fs.StringVar(&c.Output, "output", "", "報告檔案；省略則輸出 stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("benchmark 不接受位置參數")
	}
	if *reportFormat != "text" && *reportFormat != "json" {
		return fmt.Errorf("report 須為 text 或 json")
	}
	var err error
	c.Workers, err = bench.ParseWorkers(*workers)
	if err != nil {
		return err
	}
	hasIO := c.Mode == "all" || c.Mode == "disk" || c.Mode == "read" || c.Mode == "pipeline"
	var incompatible string
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "dir", "format", "keep_files":
			if !hasIO {
				incompatible = f.Name
			}
		case "layout":
			if c.Mode != "all" && c.Mode != "disk" && c.Mode != "read" {
				incompatible = f.Name
			}
		case "sync":
			if c.Mode != "all" && c.Mode != "disk" && c.Mode != "pipeline" {
				incompatible = f.Name
			}
		case "verify_case":
			if c.Mode != "quick" && c.Mode != "all" && c.Mode != "verify" {
				incompatible = f.Name
			}
		}
	})
	if incompatible != "" {
		return fmt.Errorf("--%s 不適用於此 mode", incompatible)
	}
	if err = c.Validate(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, err := bench.Run(ctx, c, stderr)
	if err != nil {
		return err
	}
	err = writeBenchmarkReport(c.Output, stdout, func(w io.Writer) error { return result.Write(w, *reportFormat) })
	if err != nil && result.Retained {
		err = errors.Join(err, os.RemoveAll(result.WorkDir))
	}
	return err
}
func writeBenchmarkReport(path string, stdout io.Writer, produce func(io.Writer) error) error {
	if path == "" {
		return produce(stdout)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".idu-report-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = produce(f); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
