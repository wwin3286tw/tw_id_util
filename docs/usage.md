# 使用說明

以下範例使用 `./bin/idu`，也可換成 `./bin/id-utils` 或 `go run ./cmd/id-utils`。目前所有命令均處理台灣國民身分證字號，直接在根層級使用。

## 建置與安裝

需要 Go 1.22 以上。Linux／macOS 執行 `make build`，會產生 `bin/id-utils` 和指向它的相對符號連結 `bin/idu`。

### 建置與安裝的差別

- `make`／`make build`：只建置至專案 bin/，立即使用 `./bin/idu --help`。
- `make install`：建置並安裝 id-utils 與 idu 連結，預設目的地為 `~/.local/bin`。

```bash
make install
# 若安裝訊息提示目錄尚未位於 PATH，請在目前 shell 執行：
export PATH="$HOME/.local/bin:$PATH"
idu --help
```

安裝預設不需要 sudo，也不會自動修改 PATH 或 shell 啟動設定。export 只影響目前 shell；若需要每次開終端都有效，可將該行加入自己的啟動設定（例如 ~/.bashrc），避免重複加入。

可自訂目的地：`make install PREFIX=/custom/prefix` 安裝到 /custom/prefix/bin；或設定 BINDIR 指定完整目錄。DESTDIR 可用於暫存打包安裝。安裝後會依 PATH 狀態顯示下一步指令；既有同名執行檔及連結會被更新。

若系統不支援符號連結，可將同一入口建置為短名稱，例如 Windows：

```powershell
go build -o bin/idu.exe ./cmd/id-utils
.\bin\idu.exe count --id '*1****6789'
```

### 避免 command not found

從專案根目錄執行：

```bash
./bin/idu --help
```

`./idu` 是找目前目錄的 idu，`idu` 是在 PATH 裡尋找，兩者都不會自動尋找 bin/。`make` 也不會將程式加入 PATH。執行檔名稱只輸入一次，不要輸入 `./bin/idu id-utils --help`。

說明範例會沿用實際執行的名稱或路徑，例如用 ./bin/idu 執行，就提示 ./bin/idu；安裝後用 idu 執行，就提示 idu。含空白或單引號的路徑會使用適合 POSIX shell 的引號。

## 命令結構與說明

```text
id-utils / idu
├── generate   隨機產生或完整列舉
├── check      驗證與通配符查詢
├── count      不列舉的組合數計算
├── mask       字號遮罩
└── benchmark  CPU、磁碟及多 worker 效能測試
```

```bash
./bin/idu --help
./bin/idu count --help
./bin/idu help count
```

各子命令的 --help 依序顯示用途、使用方式、範例與選項，包含輸出形式及重要限制。

無子命令時顯示該層說明；未知命令及無效參數回報非零狀態。說明選項以成功狀態結束。選項沿用 Go flag 慣例，`-id` 與 `--id` 均可，布林值 false 使用 `--show_status=false`；選項須在子命令之後，含 `*` 的樣式請加引號。

## generate

```bash
./bin/idu generate
./bin/idu generate --count 100 --letter A --gender 2 --output ids.zip
./bin/idu generate --all --letter A --gender 1 --output a1.zip --progress --summary
```

| 選項 | 說明 |
|---|---|
| `--count` | 隨機筆數，預設 10，可為 0，不可為負數 |
| `--all` | 依序列舉符合規則的全部字號，不重複 |
| `--letter` | 限定單一大寫字母 A–Z；省略表示全部 |
| `--gender` | 限定第二碼 1 或 2；預設 0 表示全部 |
| `--output` | 輸出 .txt／.zip，省略則輸出 stdout |
| `--progress`、`--summary` | 顯示進度／結束摘要，預設關閉 |

隨機模式可能重複，每筆最後一碼依前九碼計算。`--all` 與明確指定的 `--count` 不可並用；字母與性別篩選適用於兩種模式。

列舉順序為字母 A–Z、第二碼 1–2、第 3–9 碼由 0000000 至 9999999，末碼直接計算。固定字母與性別共 1,000 萬筆，全範圍共 5.2 億筆，完整 TXT 為 5,720,000,000 bytes（5.72 GB，約 5.33 GiB）。壓縮大小與耗時依環境而異。

## check

```bash
./bin/idu check --id A123456789
./bin/idu check --id '*12345678*' --show_status=false
./bin/idu check --id_file ids.zip --only_fail --summary
```

| 選項 | 說明 |
|---|---|
| `--id` | 單一完整字號或含 * 的十碼樣式 |
| `--id_file` | 逐行讀取 .txt／.zip，與 --id 擇一 |
| `--only_success` | 只輸出成功結果 |
| `--only_fail` | 只輸出失敗結果；與 only_success 並用時優先 |
| `--show_status` | 預設 true；false 時只輸出字號 |
| `--progress`、`--summary` | 顯示進度／結束摘要，預設關閉 |

首碼的 * 展開為 A–Z、第二碼為 1–2，其餘為數字；末碼直接計算並比對指定值。無通配符時顯示驗證結果；有通配符時逐筆列出符合結果，沒有符合結果才將原樣式列為失敗。only_fail 不會列出每個被淘汰的候選。

通配符格式錯誤時停止並回報錯誤，檔案內容錯誤包含行號。無通配符的錯誤字號顯示驗證失敗。

## count

```bash
./bin/idu count --id '*1****6789'
# 26000
./bin/idu count --id '**********'
# 520000000
./bin/idu count --id_file patterns.zip --summary
```

| 選項 | 說明 |
|---|---|
| `--id` | 單一完整字號或含 * 的十碼樣式 |
| `--id_file` | 逐行讀取 .txt／.zip，與 --id 擇一 |
| `--progress`、`--summary` | 顯示進度／結束摘要，預設關閉 |

使用檢查碼餘數的動態規劃，完全不展開候選。每筆輸入在 stdout 輸出一行純數字，沒有樣式、狀態標籤或合計行。count 不接受 only_success、only_fail、show_status 或 count_only 選項。

| 樣式 | 條件 | 符合規則的完整字號數 |
|---|---|---:|
| `**********` | 全部未知 | 520,000,000 |
| `******6789` | 已知末四碼 | 52,000 |
| `*1****6789` | 已知性別與末四碼 | 26,000 |
| `A1****6789` | 已知首碼、性別與末四碼 | 1,000 |
| `A12345****` | 已知前六碼 | 1,000 |
| `A123456789` | 完整且檢查碼正確 | 1 |
| `A123456788` | 格式正確但檢查碼錯誤 | 0 |

計算每個樣式內不重複的完整十碼字號，不是末四碼去重數，也不是已核發人數或安全評分。多行各自計算，重複行重複輸出，相互重疊樣式不做聯集去重。格式錯誤（含空行、非十碼或第二碼不合法）回報錯誤並停止。

## mask

```bash
./bin/idu mask --id A123456789
# ********89
./bin/idu mask --id A123456789 --keep_last 0
# **********
./bin/idu mask --id_file ids.zip --output masked.txt --keep_last 4
```

| 選項 | 說明 |
|---|---|
| `--id` | 單一完整且符合規則的字號 |
| `--id_file` | 逐行讀取 .txt／.zip，與 --id 擇一 |
| `--keep_last` | 保留末尾 0–4 碼，預設 2，其餘全部替換為 * |
| `--output` | 輸出 .txt／.zip，省略則輸出 stdout |

不接受通配符輸入、不自動轉大寫，也不遮罩無效字號。遇到格式、檢查碼或空行錯誤時停止，錯誤訊息不含該行原始字號；檔案內容錯誤顯示行號。參數解析錯誤使用通用訊息，避免回顯誤放在參數中的字號；檔案系統錯誤仍可能顯示路徑。

輸入與輸出必須為不同檔案，既存的硬連結／符號連結別名也會拒絕。檔案輸出全部成功後才發布，失敗時既存目標不變；stdout 失敗前可能已輸出部分遮罩結果。遮罩通常不再是完整字號，不能直接當作 mask 輸入。

遮罩不去重，不同字號可以產生相同文字；它只提供顯示保護，不代表去識別化或安全認證。mask 不提供 progress／summary。

## benchmark

```bash
./bin/idu benchmark
./bin/idu benchmark --mode generate --workers 1,2,4,8 --repeat 5
./bin/idu benchmark --mode disk --format zip --dir ./bench-data
```

預設 quick 不寫測試檔案；各組處理相同總筆數。支援 generate／verify／count／mask／disk／read／pipeline 及 all，可輸出文字或 JSON。用途、所有選項、同步及暫存清理見 [效能測試](benchmark.md)。

## 檔案行為

- TXT 每行一筆，輸出使用 LF，輸入接受 LF／CRLF。
- ZIP 固定包含一個 ids.txt，使用 Deflate 並支援 ZIP64；讀取不解壓至磁碟，缺少或重複 ids.txt、壓縮資料損壞均回報錯誤。
- 產生與讀取採串流，不累積全部結果，也不先建立完整未壓縮檔案。
- 檔案輸出先在目標目錄建立暫存檔，緩衝寫出與壓縮關閉成功後再重新命名；成功時取代同名目標，失敗時清除暫存檔。強制終止可能留下暫存檔。
- 讀取損壞檔案時，可能在偵測錯誤前已輸出部分結果。
- 更新資料須重新產生檔案，未提供壓縮檔內單筆修改或 7z。

## 進度與摘要

generate、check、count 支援 progress／summary，預設關閉，訊息只寫入 stderr。進度每秒新增一行；開啟 summary 時結束輸出摘要，只開 progress 時結束輸出最後進度。工作不足一秒仍顯示最終狀態。

generate 顯示已產生、總筆數、百分比、輸出、耗時與平均速度。零筆結束視為 100%。完成狀態等待 stdout 緩衝寫出，或輸出檔案寫出、ZIP 關閉與重新命名成功；中途顯示 100% 只代表字號已產生完。

check／count 的統計定義：

| 計數 | 定義 |
|---|---|
| 輸入 | 已開始處理的行數；--id 視為一筆 |
| 一般字號成功／失敗 | 不含 * 的輸入之檢查結果 |
| 樣式 | 含 * 的輸入筆數 |
| 有符合／無符合 | 已完整處理的樣式是否有符合字號 |
| 已檢查候選 | check 已檢查的前九碼組合，包括不符指定末碼者 |
| 符合字號 | 樣式符合結果之和，不含一般字號成功筆數，可能跨行重複 |
| 輸出 | 被篩選及寫入器接受的結果行數，可能尚在緩衝區 |

check 的篩選只影響輸出計數。count 不列舉，候選恆為 0，輸出筆數為數字結果行數。檔案不預掃描，因此沒有完成百分比；check 的大型單行樣式處理時仍持續更新候選數。顯示平均輸入／候選速度，不做跨行去重。check 的空行視為失敗字號，count 的空行視為格式錯誤，空檔案則都是零筆輸入。

處理失敗時標為未完成，保留已累積計數並回報非零狀態；數字不代表資料已成功保存。失敗樣式可能只累積部分候選／符合結果，尚未歸入有符合／無符合。參數解析或驗證失敗在統計開始前，只顯示錯誤。強制終止無法保證最後摘要；診斷寫入失敗也回報非零狀態。

## 舊版遷移

根層級的 generate、check、count、mask 是主要介面。目前沒有已規劃的其他國家功能，故不增加必要的 identity 分層。`idu identity <命令>` 已移除，請直接使用 `idu <命令>`，例如 `idu count --id '*1****6789'`。


| 舊命令 | 主要新命令 |
|---|---|
| gen_id | idu generate |
| id_guess | idu check |
| id_guess --count_only | idu count（移除 count_only 選項） |
| id_mask | idu mask |

舊 cmd/gen_id、cmd/id_guess、cmd/id_mask 仍可建置，僅呼叫 internal/cli 的共用實作。舊單連字號選項照常使用。check 也保留 count_only 作為相容選項；新操作建議使用獨立 count 子命令。

```bash
go build -o bin/gen_id ./cmd/gen_id
go build -o bin/id_guess ./cmd/id_guess
go build -o bin/id_mask ./cmd/id_mask
```

GitHub 儲存庫仍為 wwin3286tw/tw_id_util，Go module 路徑相同；本次更名的是主要執行檔與 CLI 介面。
