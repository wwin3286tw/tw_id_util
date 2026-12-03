# 效能測試

`idu benchmark` 測量應用程式工作負載及不同 worker 數的效益，使用工具自行建立的固定合規字號資料，不讀取使用者的身分證清單。

## 開始使用

```bash
make build
./bin/idu benchmark --help
# quick：產生、驗證、計數、遮罩，不建立測試資料檔案
./bin/idu benchmark
# 相同總筆數，比較不同 worker 數
./bin/idu benchmark --mode verify --workers 1,2,4,8 --records 1000000 --repeat 5
# 單檔與多分片請分開量測
./bin/idu benchmark --mode disk --format both --dir ./bench-data
./bin/idu benchmark --mode disk --layout sharded --workers 1,2,4 --format zip --dir ./bench-data
# 多 producer → 有界排序緩衝 → 單一 writer
./bin/idu benchmark --mode pipeline --workers 1,2,4 --format both --records 100000
# 完整結果包含每輪資料，存成 JSON
./bin/idu benchmark --mode all --workers 1,2,4 --format both --repeat 5 --report json --output benchmark.json
```

本機已完成五次基準與 profile，結果見 [基準紀錄](benchmark-baseline.md)。

## 模式

| --mode | 工作內容 |
|---|---|
| quick（預設） | generate、verify、count、mask |
| generate | 固定 A1 列舉範圍，僅產生及計數，不寫檔 |
| verify | 驗證預先建立的固定資料，不包含解壓或讀檔 |
| count | 輪流呼叫四個固定樣式的數學計數，每次是一次 query |
| mask | 有效字號保留末兩碼，結果不寫檔 |
| disk | 將預先格式化的資料寫成 TXT／ZIP |
| read | 讀取計時外準備的 TXT／ZIP，包含逐筆驗證 |
| pipeline | 固定範圍產生、格式化、壓縮（若為 ZIP）、單檔寫入 |
| all | 以上全部基礎模式各測一次 |

## 選項

| 選項 | 預設 | 說明 |
|---|---|---|
| --records | 100000 | 每組每輪的總筆數／查詢次數，1–1000000 |
| --workers | 1 | 正整數清單或 auto，例如 1,2,4；去重並加入 1 作基準 |
| --repeat | 3 | 正式輪數，1–20；正式比較建議至少 5 |
| --warmup | 1 | 暖身輪數，0–5，不列入結果 |
| --format | txt | txt／zip／both，僅有檔案的模式適用 |
| --layout | single | disk／read 的 single／sharded；pipeline 永遠單檔 |
| --sync | off | disk／pipeline 的 off／end，end 在檔案關閉與重新命名前要求 Sync |
| --dir | OS 暫存目錄 | 在指定父目錄建立專屬子目錄，可選擇不同磁碟 |
| --verify_case | mixed | verify 的 mixed／valid／checksum／format |
| --report | text | text／json |
| --output | 空 | 報告檔；省略則輸出 stdout |
| --keep_files | false | 成功後保留各案例最後一輪檔案，顯示路徑 |

workers 上限 256，且不可超過 records。純運算與 pipeline 每批最多 1,000 筆，實際 worker 數不超過批次數；報告同時列要求及實際數量。auto 使用程序的 GOMAXPROCS，不會自動跑一整組 1／2／4／8 矩陣。

單獨 disk／read 的 single 只接受 workers=1，平行 I/O 請使用 sharded。all 的 single I/O 只跑一個 worker，CPU 與 pipeline 照清單執行。不適用的顯式選項會報錯，例如 CPU 模式指定 dir、pipeline 指定 sharded、read 指定 sync。

## 資料與量測範圍

- 所有 worker 組使用相同總工作量，並非每個 worker 各處理 records 筆。相同輪次以旋轉順序交錯執行各案例，完整執行次序見 JSON 的 sequence。
- generate／pipeline 使用既有 Match 邏輯的前綴批次列舉，最大一百萬筆；不測 identity.Random 的速度。隨機產生的 microbenchmark 另列於下方。
- verify 的 mixed 每 20 筆有一筆檢查碼錯誤、一筆格式錯誤，其餘有效；不足一個循環按順序取樣，報告列實際有效／無效數。
- count 循環樣式為 `**********`、`*1****6789`、`A123456789`、`A*00000000`，答案分別為 520000000、26000、1、0；顯示 queries/s，不把推算的可能數當作逐筆處理數。
- fixture 建立及驗證在計時外；純運算時間包含 worker 啟動、排程、工作與合併。完整 fixtures 受 records 上限限制，benchmark 並非不限量的資料產生器。
- I/O 時間包含開檔、實際工作、Flush、ZIP Close、檔案 Close、同步（若啟用）及發布。每次回讀比對筆數、字號、順序與 SHA-256，在計時外進行。
- 單檔 ZIP 壓縮仍由一個 writer 完成；sharded ZIP 有多個檔案及不同字典，不與 single 共用加速比基準。
- sync=end 僅同步檔案本身，不同步目錄，不代表硬體斷電保證；sync=off 可能主要量到 OS 快取。回讀檢查也會影響後續快取，因此不宣稱冷快取效能。
- 一百萬筆原始 TXT 約 11 MB，適合應用流程比較，不是磁碟持續頻寬測試。不同目錄、檔案系統與機器的結果不能直接當作程式優化成果。

## 報告與單位

文字報告分成時間／吞吐量、配置／正確性及 I/O 三個表，避免所有欄位擠在同一列。JSON 包含 schema_version、環境、有效設定、每輪結果與各組 min／median／max。

- IDs/s 為字號數除以時間；count 用 queries/s。
- raw MB/s 使用未壓縮 bytes，1 MB = 1000000 bytes；output/raw 是實際檔案大小除以原始大小。
- speedup 為相同 mode／case／format／layout／sync 的單 worker 中位數除以本組中位數；efficiency 為 speedup 除以實際 worker 數。
- 任一樣本短於 1 ms，就標示樣本過短且不計算該組加速比。缺少有效基準時為 N/A／JSON null，沒有超線性加速或最低速度的通過門檻。
- allocated_bytes、allocations 是每輪 runtime 計數差值，包含 worker、管理與可能的背景配置，不是 peak heap／RSS。文字表顯示每輪平均，不是每筆字號的 B/op。
- valid／invalid 僅於 verify／read 有意義；value 為 count 答案總和，或 mask 結果長度總和。generate 正確性依既有函式測試、預期筆數及 pipeline 回讀驗證，不把未逐筆驗證的結果列為 valid。
- CPU 型號與檔案系統無法可靠取得時標 unknown；環境提供 Go 版本、OS／架構、邏輯 CPU、GOMAXPROCS、commit（可取得時）及時間。使用未提交版本建置時，commit 不能代表完整工作目錄內容。

進度與測試計畫寫 stderr；stdout 只有報告。測試失敗不發布成功報告，output 既有內容維持原狀。報告發布失敗時會清理本次 keep_files 資料。

## 暫存與中止

預設每輪驗證後刪除測試檔，全部結束時刪除專屬目錄；不覆蓋 dir 中的既有資料。keep_files 僅保留成功案例最後一輪，並在報告標示 retained_files=true。

Ctrl+C 會取消、等待 worker／writer 結束及清理，以非零狀態結束。強制 kill 或斷電可能留下專屬目錄。報告中 work_dir 可記錄已刪除目錄的位置，是否保留以 retained_files 判定。

## 開發用 microbenchmark 與 profile

```bash
make bench       # identity，五次
make bench-io    # I/O／壓縮，五次
# 短量測只確認可執行，不當成效能基準
go test ./internal/identity ./internal/idfile -run '^$' -bench . -benchtime=1x
# 固定參數的較短基準
go test ./internal/identity ./internal/idfile -run '^$' -bench . -benchmem -benchtime=100ms -count=5
mkdir -p .bench
go test ./internal/identity -run '^$' -bench '^BenchmarkCount/AllUnknown$' \
  -benchtime=3s -cpuprofile .bench/count.cpu -o .bench/identity.test
go tool pprof -top .bench/identity.test .bench/count.cpu
```

.bench/ 不納入 git，存放本機完整原始結果與 profile。Go 的 ns/op、B/op、allocs/op 以一次呼叫／整批操作為單位；Match 額外回報 IDs/s，I/O 的 MB/s 使用原始資料量。測量不用 race detector，但正確性測試仍執行 `go test -race ./...`。

CI 僅驗證小規模模式的正確性、JSON、同步與短 microbenchmark，不以耗時設通過條件。多 worker 的效益要以固定環境重複量測決定；目前正常 generate／check 等命令不新增 workers 選項。
