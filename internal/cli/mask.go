package cli

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

func RunMask(args []string, stdout, stderr io.Writer) error {
	return runMask(args, stdout, stderr, "id-utils mask")
}

func runMask(args []string, stdout, stderr io.Writer, name string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	commandHelp(fs, name,
		"遮罩符合規則的台灣國民身分證字號，預設只保留末兩碼。\n支援單筆或 TXT／ZIP 批次處理；遇到無效字號會停止並回報錯誤。\n遮罩結果每行一筆，可能重複，僅供顯示保護，不可作為身分驗證。",
		"--id A123456789")
	var diagnostics bytes.Buffer
	fs.SetOutput(&diagnostics)
	id := fs.String("id", "", "需要遮罩的完整字號")
	input := fs.String("id_file", "", "逐行讀取 .txt 或 .zip（內含 ids.txt）")
	output := fs.String("output", "", "輸出 .txt 或 .zip；省略則輸出終端")
	keep := fs.Int("keep_last", 2, "保留末碼數（0–4），預設為 2")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			if _, e := io.Copy(stderr, &diagnostics); e != nil {
				return e
			}
			return err
		}
		return fmt.Errorf("參數錯誤，請執行：%s --help", name)
	}
	// Positional arguments may contain raw IDs; do not echo them in errors.
	if fs.NArg() != 0 {
		return fmt.Errorf("不接受位置參數")
	}
	if (*id == "") == (*input == "") {
		return fmt.Errorf("請指定 -id 或 -id_file，兩者擇一")
	}
	if *keep < 0 || *keep > 4 {
		return fmt.Errorf("-keep_last 須為 0–4")
	}
	if *input != "" && *output != "" {
		in, err := filepath.Abs(*input)
		if err != nil {
			return err
		}
		out, err := filepath.Abs(*output)
		if err != nil {
			return err
		}
		if in == out {
			return fmt.Errorf("輸入與輸出路徑不可相同，請另存遮罩結果")
		}
		// Also reject existing aliases such as hard links and symlinks.
		inInfo, inErr := os.Stat(in)
		outInfo, outErr := os.Stat(out)
		if inErr == nil && outErr == nil && os.SameFile(inInfo, outInfo) {
			return fmt.Errorf("輸入與輸出不可指向同一檔案")
		}
	}
	return idfile.Write(*output, stdout, func(w io.Writer) error {
		visit := func(s string) error {
			masked, err := identity.Mask(s, *keep)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(w, masked)
			return err
		}
		if *id != "" {
			return visit(*id)
		}
		return idfile.Read(*input, visit)
	})
}
