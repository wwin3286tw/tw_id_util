# 統一 CLI 遷移規劃

狀態：已實作；遷移與驗收方式如下。

## 目標

正式執行檔名稱為 `id-utils`，短名稱 `idu` 指向同一執行檔。`utils` 表達工具集合；`identity` 為功能領域，先支援台灣國民身分證字號。

```text
id-utils / idu
└── identity
    ├── generate
    ├── check
    ├── count
    └── mask
```

## 決策與實作順序

1. 將現有三個 CLI 的實作與測試移入 `internal/cli`，共用既有 identity、idfile 與 report 模組。
2. 新增 `cmd/id-utils` 單一主要入口，提供根命令、identity 群組、各子命令的說明與錯誤處理。
3. 將數學計數提供為獨立的 `identity count`，每筆輸入輸出一行數字；不註冊查詢結果篩選及狀態顯示選項。
4. 保留舊的 gen_id、id_guess、id_mask 建置入口作為精簡相容包裝，不複製功能實作。舊 id_guess 的 -count_only 保留，新文件以 identity count 為主要介面。
5. 沿用現有參數名稱，接受 Go flag 支援的單／雙連字號，避免在改命令結構時同時改參數語意。
6. 以相對符號連結建立 idu，Windows 可將相同入口建置為 idu.exe；不依賴使用者的 shell alias。
7. 更新 README、使用文件及 CI，驗收後提交並推送。

## 驗收

- 根命令、identity 群組及四個子命令可顯示說明；錯誤命令與缺少必要參數回報非零狀態。
- generate、check、count、mask 的 stdout 與舊版功能一致。
- id-utils 與 idu 對同樣輸入產生一致的結果。
- TXT／ZIP、進度摘要、遮罩錯誤不回顯原始內容及寫檔失敗處理維持既有行為。
- 舊命令包裝仍可建置並通過基本執行驗證。
- 通過 go test -race ./...、go vet ./...、格式檢查、建置及 GitHub CI。

## 範圍

本次統一執行檔與命令命名。GitHub 儲存庫網址與 Go module 路徑沿用 tw_id_util；平行處理及其他識別碼類型留待後續需求。
