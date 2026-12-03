# tw_id_util

台灣國民身分證字號的產生、驗證與通配符查詢工具，支援 TXT 與 ZIP 串流讀寫。

輸出符合格式與檢查碼規則，不代表號碼已實際核發，也不涵蓋外來人口統一證號。

## 建置

需要 Go 1.22 以上，僅使用標準函式庫。

```bash
go build -o bin/gen_id ./cmd/gen_id
go build -o bin/id_guess ./cmd/id_guess
```

也可將下列指令中的 `./bin/gen_id` 換成 `go run ./cmd/gen_id`，`./bin/id_guess` 換成 `go run ./cmd/id_guess`。舊版根目錄的兩個 main 檔案已移到 `cmd/`，請更新原有執行指令。

## 產生字號

隨機模式預設產生 10 筆，可能重複；每筆最後一碼由前九碼計算。

```bash
./bin/gen_id
./bin/gen_id -count 100 -output ids.txt
./bin/gen_id -count 100 -letter A -gender 2 -output ids.zip
```

| 選項 | 說明 |
|---|---|
| `-count` | 隨機產生筆數，預設 10；可為 0，不可為負數 |
| `-all` | 依序列舉所有符合規則的字號，不重複 |
| `-letter` | 限定單一大寫字母 A–Z；省略表示全部 |
| `-gender` | 限定第二碼 1 或 2；預設 0 表示全部 |
| `-output` | 輸出 `.txt` 或 `.zip`；省略則輸出終端 |
| `-help` | 顯示說明 |

`-all` 不可與明確指定的 `-count` 同時使用。篩選條件同時適用於隨機及列舉模式。

```bash
./bin/gen_id -all -letter A -gender 1 -output a1.zip
./bin/gen_id -all -output ids.zip
```

列舉順序為字母 A–Z、第二碼 1–2、第 3–9 碼由 0000000 至 9999999，第 10 碼直接計算。固定字母和第二碼共有 1,000 萬筆，完整範圍共有 5.2 億筆。以每筆 10 個字元加 LF 換行計，完整 TXT 為 5,720,000,000 bytes（5.72 GB，約 5.33 GiB）。壓縮大小與執行時間依內容及環境而異。

## 驗證與通配符查詢

```bash
./bin/id_guess -id A123456789
./bin/id_guess -id 'A123****89' -only_success
./bin/id_guess -id '*12345678*' -show_status=false
./bin/id_guess -id_file ids.txt -only_fail
./bin/id_guess -id_file ids.zip -only_fail
```

| 選項 | 說明 |
|---|---|
| `-id` | 單一字號或含 `*` 的十碼樣式 |
| `-id_file` | 逐行讀取 `.txt` 或 `.zip` 內的 `ids.txt` |
| `-only_success` | 只輸出成功結果 |
| `-only_fail` | 只輸出失敗結果；與 `-only_success` 並用時優先 |
| `-show_status` | 預設 true；設為 false 時只輸出字號 |
| `-help` | 顯示說明 |

`-id` 和 `-id_file` 必須擇一。含 `*` 的樣式請加引號，以免被 shell 展開。

通配符依位置展開：首碼 A–Z、第二碼 1–2，其餘為數字。末碼直接計算並與指定值比對。結果逐筆輸出，完整未知樣式仍會產生大量資料。

無通配符的字號直接顯示驗證結果；有通配符時列出所有符合規則的字號，沒有符合結果才將原樣式列為失敗。`-only_fail` 不會列出被淘汰的每個候選號碼。通配符樣式格式錯誤時回報錯誤並停止；檔案錯誤訊息會包含行號。

## 檔案行為

- TXT 使用每行一筆及 LF 換行；ZIP 固定包含一個 `ids.txt`，使用 Deflate 壓縮並支援 ZIP64。
- 產生與讀取皆串流處理，不將所有號碼載入記憶體，也不先建立完整的未壓縮檔案。
- 寫入檔案時先在目標目錄建立暫存檔，完成寫入與關閉後才重新命名；成功時取代同名目標，失敗時清除暫存檔。強制終止程序可能留下暫存檔。
- ZIP 讀取不解壓到磁碟。缺少或包含重複的 `ids.txt`、ZIP 損壞、讀寫失敗，均以非零狀態結束。串流讀取損壞 ZIP 時，可能在偵測錯誤前已輸出部分結果。
- 第一版支援 TXT／ZIP 建立與讀取。更新資料時重新產生檔案；不提供壓縮檔內單筆修改，也未支援 7z。

## 測試

```bash
go test ./...
go vet ./...
# 選用：實際寫入並解壓超過 4 GiB 的 ZIP64 成員
TW_ID_TEST_ZIP64=1 go test ./internal/idfile -run TestZIP64 -v
```

測試涵蓋格式與檢查碼、隨機產生、獨立暴力比對列舉結果、回呼中止、TXT／ZIP 往返、損壞 ZIP、輸出失敗與 CLI 選項。

## 持續整合

GitHub Actions 會在 push 與 pull request 時，以 Go 1.22 及目前穩定版執行格式檢查、建置、race detector 測試及 `go vet`。Actions 使用固定的 commit SHA。

需要驗證大型壓縮檔時，可在 GitHub 的 Actions → CI → Run workflow 勾選 `zip64`，額外執行超過 4 GiB 的串流測試。
