# id-utils（idu）

識別碼工具組，目前提供台灣國民身分證字號的產生、驗證、通配符查詢、組合數計算與遮罩，支援 TXT／ZIP 串流讀寫。

符合格式與檢查碼不代表號碼已實際核發，也不涵蓋外來人口統一證號。遮罩只提供顯示保護，組合數不是安全評分。

## 建置與快速開始

需要 Go 1.22 以上，僅使用標準函式庫。Linux／macOS 可使用：

```bash
make build
# bin/idu 是指向同一個 id-utils 執行檔的相對符號連結
./bin/idu --help
./bin/idu generate --count 100 --output ids.zip --summary
./bin/idu check --id_file ids.zip --only_fail --summary
./bin/idu check --id 'A123****89' --only_success
./bin/idu count --id '*1****6789'
# 26000
./bin/idu mask --id A123456789
# ********89
```

不使用 Make 或符號連結也可直接建置；Windows 可將輸出命名為 `idu.exe`：

```bash
go build -o bin/id-utils ./cmd/id-utils
go run ./cmd/id-utils count --id '*1****6789'
```

`id-utils` 和 `idu` 使用相同的命令結構。`utils` 表示工具集合，`generate`、`check`、`count`、`mask` 是子命令。

完整列舉共 5.2 億筆，TXT 約 5.72 GB，採逐筆產生與寫出。generate、check、count 的 `--progress` 與 `--summary` 預設關閉，開啟後診斷只寫入 stderr，stdout 保留結果。

## 效能測試

```bash
./bin/idu benchmark --help
./bin/idu benchmark --mode verify --workers 1,2,4,8 --records 1000000 --repeat 5
./bin/idu benchmark --mode all --workers 1,2,4 --format both --report json --output benchmark.json
```

要只跑一組、讓 CPU 工作至少持續一秒：

```bash
./bin/idu benchmark --mode count --workers auto --records 1000000 --min_duration 1s --baseline=false --repeat 1 --warmup 0
```

此模式持續提供 CPU 工作，但不保證作業系統顯示 100% 使用率。預設 quick 只測 CPU。可測產生、驗證、計數、遮罩、磁碟讀寫及多 worker pipeline；相同總工作量比較，檔案會回讀驗證並預設清理。測試中的並行處理不會改變既有命令行為。完整說明見 [效能測試](docs/benchmark.md)。

## 直接輸入 idu（安裝）

`make`／`make build` 只產生專案內的 `bin/idu`，因此建置後請使用 `./bin/idu`。若希望在任何目錄直接輸入 `idu`：

```bash
make install
export PATH="$HOME/.local/bin:$PATH"
idu --help
```

預設安裝至 `~/.local/bin`，不需要 sudo。上面的 export 只影響目前 shell；若該目錄未在 PATH，可將這一行加入自己的 shell 啟動設定（例如 Bash 的 ~/.bashrc），再開啟終端。安裝程序會顯示 PATH 提示，不會自行修改 shell 設定。

執行檔名稱只輸入一次：`./bin/idu --help`；不要寫成 `./bin/idu id-utils --help`。

## 文件與結構

- [Benchmark 基準](docs/benchmark-baseline.md)：本機五次量測、環境與 profile 摘要。
- [Benchmark 規劃](docs/benchmark-plan.md)：`idu benchmark` 多模式、worker 比較、磁碟測試與驗收標準。
- [使用說明](docs/usage.md)：命令、安裝、舊版遷移、ZIP、遮罩及統計。
- [字號規則](docs/rules.md)：格式、字母對照、檢查碼與動態規劃計數。
- [統一 CLI 遷移規劃](docs/cli-plan.md)：命名、相容策略與驗收。
- [進度與統計整合規劃](docs/progress-plan.md)：統計設計及驗收方式。

```text
cmd/id-utils/     主要 CLI 入口
cmd/gen_id/       舊版相容入口
cmd/id_guess/     舊版相容入口
cmd/id_mask/      舊版相容入口
internal/cli/     命令路由與 CLI 實作
internal/benchmark/ 測試矩陣、worker、量測與報告
internal/identity/ 字號規則、產生、列舉、計數與遮罩
internal/idfile/  TXT／ZIP 串流讀寫
internal/report/  共用進度與統計
docs/             詳細文件
```

## 測試與 CI

```bash
go test -race ./...
go vet ./...
# 選用：實際寫入並解壓超過 4 GiB 的 ZIP64 成員
TW_ID_TEST_ZIP64=1 go test ./internal/idfile -run TestZIP64 -v
```

GitHub Actions 在 push／pull request 時，以 Go 1.22 與目前穩定版執行格式檢查、建置、統一 CLI 與 idu 連結的基本驗證、race detector 測試及 go vet。Actions 使用固定 commit SHA。

需要驗證大型壓縮檔時，可在 Actions → CI → Run workflow 勾選 zip64。
