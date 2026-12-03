# 本機 benchmark 基準

測量版本：`90212cb33d0bd913e410dff783b464037b317bbf`，工作目錄乾淨（modified=false）。

環境：Go 1.22.2、Linux amd64、16 個邏輯 CPU、GOMAXPROCS=16。CPU 型號由 Go microbenchmark 顯示為 AMD Ryzen 7 5800U；CLI 不自行推測 CPU 型號／檔案系統，對應欄位仍為 unknown。

此結果僅作同機器後續比較，不是跨平台效能承諾。資料量較小且 I/O 可能命中快取，不能用來推論磁碟硬體頻寬。

## 執行條件

每組 100,000 筆、暖身一次、正式五次；TXT／ZIP 內容相同，sync=off。各組使用同一總工作量，CPU 與單檔 pipeline 實際 workers 為 1／2／4／8。

```bash
./bin/idu benchmark --mode all --records 100000 --workers 1,2,4,8 --repeat 5 --warmup 1 --format both --report json --output .bench/baseline-all.json
./bin/idu benchmark --mode disk --layout sharded --records 100000 --workers 1,2,4,8 --repeat 5 --warmup 1 --format both --report json --output .bench/baseline-sharded.json
```

## CPU 與單檔 pipeline 中位數

| 模式 | 1 worker（ms） | 2 workers（ms） | 4 workers（ms） | 8 workers（ms） | 8 workers 加速比 |
|---|---:|---:|---:|---:|---:|
| generate：固定列舉 | 6.554 | 3.546 | 2.515 | 1.271 | 5.15x |
| verify：90% 有效混合 | 3.132 | 1.779 | 1.136 | 0.775 | N/A（樣本過短） |
| count：四種樣式輪流 | 129.591 | 64.884 | 33.459 | 19.989 | 6.48x |
| mask：保留末兩碼 | 13.172 | 6.318 | 3.552 | 2.247 | 5.86x |
| pipeline：單檔 TXT | 9.366 | 6.827 | 3.394 | 2.624 | 3.57x |
| pipeline：單檔 ZIP | 50.198 | 44.506 | 41.722 | 42.239 | 1.19x |

verify 的 8 workers 樣本中有短於 1 ms 者，因此保留時間但不發布加速比；需要增加 records 再比較。count 的 100,000 筆指 100,000 次樣式查詢，不是其推算的身分證可能數。

## 分片寫入中位數

| 模式 | 1 worker（ms） | 2 workers（ms） | 4 workers（ms） | 8 workers（ms） |
|---|---:|---:|---:|---:|
| disk：sharded TXT | 1.503 | 1.189 | 0.812 | 0.800 |
| disk：sharded ZIP | 40.976 | 20.974 | 11.160 | 8.526 |

分片 ZIP 的壓縮工作可以分開執行，但輸出是多個檔案、字典也不同；這不是單檔 ZIP 的同等加速。所有檔案均在計時外回讀確認內容、筆數及 SHA-256，測量後已清除。

## Microbenchmark 與 CPU profile

開發用 identity 與 idfile 共 27 個子案例，以 -benchtime=100ms -count=5 執行，共 135 筆量測通過。原始結果保留於本機 .bench/microbench.txt，這些每操作配置量與 CLI 的每輪配置量不可混用。

另對 BenchmarkCount/AllUnknown 使用 -benchtime=3s 及 CPU profile。含測試自動校準的 profile 約 6.41 秒，Count 本體 flat 約 89.44%，runtime.duffcopy 約 9.28%；此結果只描述該樣式的計數成本，不代表所有模式都有同一瓶頸。

## 觀察與後續

- 純運算案例有機會受益於多 worker，但驗證工作太短時，量測噪音與排程成本相對明顯。
- TXT pipeline 在這次設定下較能受益於 producer 並行；單檔 ZIP 只有約 1.2 倍，符合序列 writer／壓縮限制的推論，仍需針對該流程取 profile 才能進一步歸因。
- 不因本機測到加速，就自動為既有命令開啟多執行緒；若要擴充產品選項，需另驗證排序、記憶體上限及不同檔案條件。

## 原始產物

完整每輪 JSON、量測日誌、microbenchmark 與 profile 位於本機忽略目錄 .bench/，不提交二進位或大量原始產物。本文件保留摘要及重跑指令。

- baseline-all.json SHA-256：`4eddae98f0efd2a96bb93c1bda4476e33e009ebeb063a5bf9f2e7a4cebc010f2`
- baseline-sharded.json SHA-256：`fcca14fc6d098e43987be826d4cac02eca7093afeb0f08370ac9876df48f969b`
