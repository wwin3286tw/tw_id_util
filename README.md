# tw_id_util

台灣國民身分證字號的產生、驗證、通配符查詢、組合數計算與遮罩工具，支援 TXT／ZIP 串流讀寫及選用的進度與統計。

輸出符合格式與檢查碼規則，不代表號碼已實際核發，也不涵蓋外來人口統一證號。

## 建置與快速開始

需要 Go 1.22 以上，僅使用標準函式庫。

```bash
go build -o bin/gen_id ./cmd/gen_id
go build -o bin/id_guess ./cmd/id_guess
go build -o bin/id_mask ./cmd/id_mask

./bin/gen_id -count 100 -output ids.zip -summary
./bin/id_guess -id_file ids.zip -only_fail -summary
./bin/id_guess -id 'A123****89' -only_success
# 已知性別與末四碼，直接計算組合數：26000
./bin/id_guess -id '*1****6789' -count_only
# 只保留末兩碼：********89
./bin/id_mask -id A123456789
# 固定 A1 前綴，完整列舉 1,000 萬筆
./bin/gen_id -all -letter A -gender 1 -output a1.zip -progress -summary
```

也可使用 `go run ./cmd/gen_id`、`go run ./cmd/id_guess` 或 `go run ./cmd/id_mask`。舊版根目錄的兩個 main 檔案已移到 `cmd/`，請更新原有執行指令。

完整列舉共 5.2 億筆，TXT 約 5.72 GB；採逐筆產生與寫出。`gen_id` 與 `id_guess` 的 `-progress` 和 `-summary` 預設關閉，開啟後只將診斷寫入 stderr，stdout 保留結果。

遮罩只提供顯示保護，組合數也不是安全評分；兩者均無法取代身分驗證與存取權限檢查。

## 文件與結構

- [使用說明](docs/usage.md)：完整 CLI 選項、組合數計算、遮罩、ZIP 行為與進度統計。
- [字號規則](docs/rules.md)：格式、字母對照與檢查碼。
- [進度與統計整合規劃](docs/progress-plan.md)：範圍、實作決策與驗收方式。

```text
cmd/              CLI 入口：gen_id、id_guess、id_mask
internal/identity 格式驗證、檢查碼、隨機產生、列舉、計數與遮罩
internal/idfile   TXT／ZIP 串流讀寫
internal/report   共用進度與統計
docs/            詳細文件
```

## 測試

```bash
go test -race ./...
go vet ./...
# 選用：實際寫入並解壓超過 4 GiB 的 ZIP64 成員
TW_ID_TEST_ZIP64=1 go test ./internal/idfile -run TestZIP64 -v
```

## 持續整合

GitHub Actions 會在 push 與 pull request 時，以 Go 1.22 及目前穩定版執行格式檢查、建置、race detector 測試及 `go vet`。Actions 使用固定的 commit SHA。

需要驗證大型壓縮檔時，可在 GitHub 的 Actions → CI → Run workflow 勾選 `zip64`，額外執行超過 4 GiB 的串流測試。
