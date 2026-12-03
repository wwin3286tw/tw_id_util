# CLI 結構與 UX 改善規劃

狀態：已實作；下列為目前的決策及驗收方式。

## 目標與命令結構

正式執行檔為 id-utils，短名稱 idu 指向同一執行檔。utils 表示工具集合。目前功能均處理台灣國民身分證字號，沒有已規劃的其他國家功能，因此將產生、驗證、計數與遮罩直接放在根層級。

```text
id-utils / idu
├── generate
├── check
├── count
└── mask
```

identity 群組已移除，只提供根層級四個功能，避免同一操作有兩種命令結構。

## UX 問題與處理

- 建置後以 ./bin/idu 執行，說明卻推薦未安裝的 id-utils：以 os.Args[0] 將實際名稱／路徑帶入所有層級的說明及例子，含空白或單引號的路徑採 POSIX shell 引號。
- make 被誤認為安裝：明確分為 build 與 install；建置完成即顯示可用指令。
- 安裝後仍找不到命令：make install 預設安裝至 ~/.local/bin，檢查 PATH 並顯示對應下一步，不自行修改 shell 設定。
- 重複輸入執行檔名稱：對已知重複名稱提供具體修正指令，未知輸入仍不原樣回顯。
- 只有一個 identity 群組卻多一層操作：四個功能提升至根層級，移除舊群組。

## 程式與相容性

- cmd/id-utils 為主要入口，internal/cli 共用命令路由與功能實作。
- 舊 gen_id、id_guess、id_mask 保留精簡包裝；舊 count_only 仍支援，新文件以獨立 count 命令為主。
- 原參數名稱及單／雙連字號行為沿用 Go flag；輸出結果與 stderr 診斷分開。
- Make build 建置一個執行檔及相對的 idu 連結；Windows 可直接建置同一入口為 idu.exe。
- Make install 支援 PREFIX、BINDIR、DESTDIR；安裝與暫存打包均有對應提示。
- GitHub 儲存庫與 Go module 沿用 tw_id_util。

## 驗收

- 根層級四命令與舊獨立入口的功能結果一致，說明與結束狀態正確；identity 群組回報未知命令。
- ./bin/idu 的範例可直接複製執行；安裝後以 idu 呼叫時，不提示未安裝名稱或僅適用於原始碼目錄的操作。
- 含空白／單引號的執行路徑、含空白的安裝目的地、PATH 已含／未含安裝目錄、DESTDIR 暫存安裝均驗證。
- 原 TXT／ZIP、進度摘要、遮罩隱私與失敗檔案處理保持原行為。
- 執行 go test -race ./...、go vet ./...、建置、CLI 整合測試及 GitHub CI（含安裝驗證）。
