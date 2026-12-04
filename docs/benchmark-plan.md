# idu benchmark 規劃

狀態：已實作。操作方式與實際量測範圍見 [效能測試](benchmark.md)；以下保留設計與驗收規格。

## 目標與範圍

新增根層級命令 `idu benchmark`，讓使用者測量產生、驗證、計數、遮罩、TXT／ZIP 讀寫及多執行緒效益。以相同工作量比較不同 worker 數，分開呈現 CPU、壓縮、磁碟與端到端流程。

Go 的並行實作採固定數量 goroutine，由執行環境排程至 OS 執行緒；workers 是工作數，不是指定 OS 執行緒數。benchmark 中的並行實驗不會自動改變既有 generate／check／count／mask 的行為。

維持 Go 1.22 與標準函式庫。保留 Go testing.B microbenchmark，供開發者觀察每次呼叫的配置與 profile；CLI 提供有限、可理解的測試套件與報告。

## 命令與使用範例

```bash
# 預設 quick：CPU 模式，不寫測試檔案
idu benchmark

# 產生相同數量的字號，比較 1／2／4／8 個 worker
idu benchmark --mode generate --workers 1,2,4,8 --records 1000000

# 大量驗證，含有效、檢查碼錯誤、格式錯誤的固定混合資料
idu benchmark --mode verify --workers 1,2,4,8 --repeat 5

# 量測所選磁碟：單檔 TXT／ZIP，各跑一次單 worker 基準
idu benchmark --mode disk --format both --dir ./bench-data --repeat 5

# 多個 worker 各寫一個分片，總筆數仍固定
idu benchmark --mode disk --layout sharded --workers 1,2,4,8 --format zip --dir ./bench-data

# 產生 → 有界佇列 → 單一檔案寫入，測量實際整體效益
idu benchmark --mode pipeline --workers 1,2,4,8 --format both --dir ./bench-data

# 全模式，輸出可比較的 JSON 報告
idu benchmark --mode all --workers 1,2,4,8 --format both --report json --output benchmark.json
```

benchmark --help 應包含用途、測試模式、預設工作量、哪些模式寫檔、結果單位、暫存清理與例子，沿用實際呼叫名稱／路徑。

## 測試模式

| mode | 測量工作 | 是否寫測試檔案 | worker 行為 |
|---|---|---|---|
| quick（預設） | generate、verify、count、mask | 否 | 依 workers 清單逐一測量 |
| generate | 產生合規字號，不格式化為文字檔、不寫入磁碟 | 否 | 分割相同列舉範圍，最後合併筆數 |
| verify | 對預先建立的固定字號資料呼叫 identity.Valid | 否 | 分割輸入，分別累積有效／無效數 |
| count | 對固定樣式呼叫 identity.Count，涵蓋全未知與部分已知 | 否 | 平行處理多個樣式；一個樣式內不再拆 worker |
| mask | 對固定有效字號呼叫 identity.Mask，預設保留末兩碼 | 否 | 分割輸入，輸出不寫檔 |
| disk | 將相同的預先格式化資料寫成 TXT／ZIP，包含關閉與檔案發布 | 是 | single 為一個寫入器；sharded 為各 worker 寫自己的檔案 |
| read | 讀取預先準備的 TXT／ZIP 並驗證每筆字號 | 是，準備 fixture | single 依序讀取；sharded 平行讀取各自分片 |
| pipeline | 字號產生、文字格式化、可選壓縮與檔案寫入的端到端流程 | 是 | 多個 producer、一個 writer，輸出維持既定順序 |
| all | 執行上述所有基礎模式 | 是 | 依各模式實際能支援的結構執行 |

quick 與 all 是套件，不重複執行自己已包含的基礎模式。所有案例依序執行，不讓不同模式或不同 worker 組同時競爭資源。

## 選項規劃

| 選項 | 預設 | 語意 |
|---|---|---|
| --mode | quick | quick／generate／verify／count／mask／disk／read／pipeline／all |
| --records | 100000 | 每個案例每次量測的總筆數，與 worker 數無關；count 表示樣式呼叫次數 |
| --workers | 1 | 逗號分隔正整數或 auto；例如 1,2,4,8 |
| --repeat | 3 | 每組正式量測次數，建議正式比較至少 5 次 |
| --warmup | 1 | 每組暖身次數，不計入正式結果 |
| --format | txt | txt／zip／both，僅用於包含檔案的模式 |
| --layout | single | single／sharded，僅適用 disk、read；pipeline 固定單檔 |
| --sync | off | off／end；end 在寫檔結尾要求 OS 同步資料，僅適用 disk、pipeline |
| --dir | OS 暫存目錄 | 在此目錄下建立專屬測試子目錄，決定測試資料所在檔案系統 |
| --verify_case | mixed | mixed／valid／checksum／format，僅用於 verify |
| --report | text | text／json |
| --output | 空 | 報告檔案路徑；省略時寫 stdout |
| --keep_files | false | 成功後保留最後一次測試資料，報告其位置；預設全部清理 |

### 參數邊界與 UX

- 預設只做 CPU quick，records 初版限制 1 至 1,000,000，避免不知情地產生大量工作。將來要支援更大磁碟測試，需另加資源估算及串流 fixture 設計。
- workers 去重，auto 使用當前可用 GOMAXPROCS。為計算加速比，缺少 1 時加入單 worker 基準，並在執行計畫中明列實際清單。初版限制不超過 256 且不超過 records。
- repeat 限制 1–20，warmup 限制 0–5；各組總 records 固定，不是每個 worker 各跑 records 筆。
- 單獨 mode=disk／read、layout=single 只接受 workers=1；傳入其他 worker 數時明確提示改用 sharded。all 模式則明列 single I/O 只跑 workers=1，不把重複測試偽裝成平行寫入。
- 指定不適用的選項時回報錯誤，例如 CPU 模式指定 dir、mask 指定 sync、pipeline 指定 sharded；以是否明確傳入判定，內建預設不算衝突。
- 開始前在 stderr 顯示有效模式、工作量、worker 組、重複次數、原始資料大小及測試目錄。測試進度只在案例邊界更新，避免每筆記錄鎖定／輸出影響測量。
- stdout 只輸出報告；錯誤與進度寫 stderr。output 指定時報告以暫存檔發布，失敗不覆蓋既有報告。

## 資料與可比性

### 產生

預設測量固定、不重複的列舉範圍，使用現有 identity.Match／CheckDigit，不另複製檢查碼公式。可將範圍切為固定前綴的小批次，例如 `A10000****` 為 1,000 筆，再交給不同 worker；最後一批按剩餘筆數處理。

workers=1 與多 worker 使用同一組分割與同一批次邏輯，只有 worker 數不同。回呼只計數或交給後續階段，不加入額外逐筆驗證。另以獨立正確性測試確認範圍完整、沒有重複或遺漏。

既有隨機產生器另外保留在 Go microbenchmark 測試 identity.Random。CLI 第一版用固定列舉作為 generate 案例，避免不同 worker 的隨機序列差異影響比較；help 與報告需明寫生成方式，不宣稱已測量隨機產生速度。

### 驗證與遮罩

fixture 在計時外建立，所有 worker 組使用相同的資料與切分規則。mixed 使用 90% 有效、5% 檢查碼錯誤、5% 格式錯誤；小樣本以固定取整規則建立並記錄實際數量，不假設比例一定整除。checksum 只改檢查碼，format 使用固定違規字元或性別碼。

verify 量測涵蓋實際 identity.Valid 呼叫，不混入字號產生、ZIP 解壓或終端輸出。mask fixture 僅使用有效字號，避免中途錯誤改變工作量。

### 計數

輪流測量 `**********`、`*1****6789`、`A123456789`、`A*00000000` 等固定樣式。統計實際計算幾個樣式，使用 queries/s；不得將推算出的 5.2 億種可能算作已逐筆處理量。

### I/O 與壓縮

- disk 使用事先格式化的相同內容，排除字號產生；read 使用計時外準備的相同 fixture，包含解壓與逐筆驗證。
- 每筆文字為十個字元加 LF。第一版上限一百萬筆，原始文字約 11 MB；這是應用程式檔案流程量測，不宣稱是磁碟持續頻寬測試。
- 使用依序且不同的合規字號，不使用全零或單一字號重複資料來製造不具代表性的壓縮率。
- single 與 sharded 分開列示。多分片 ZIP 有不同的壓縮字典、檔頭與多個輸出檔，不能直接宣稱等同單一 ZIP 的多執行緒加速。
- sync=off 測的是一般緩衝寫入、Flush／Close／重新命名；可能受 OS 快取影響，不宣稱資料已持久保存。
- sync=end 的同步動作必須納入時間，報告明列平台支援與實際同步範圍；不可靜默忽略同步失敗，也不可將同步結果當成硬體斷電保證。
- TXT 與 ZIP 使用同一原始資料量；分別回報未壓縮 bytes、實際檔案 bytes、壓縮率與時間。

## 多執行緒設計

採固定 worker pool、有界佇列及批次處理，不為每筆字號開 goroutine。任務數不足時不啟動空 worker，報告同時列出要求與實際 worker 數。

計數器由各 worker 在本地累積，完成後合併，避免每筆使用共用鎖或 atomic 影響結果。GOMAXPROCS 保持本次程序設定，不跟著 workers 任意改變；報告記錄 workers、邏輯 CPU 數與 GOMAXPROCS，不能把兩者混為一談。

pipeline 的單一 writer 按批次序號維持輸出順序，限制未完成的批次窗口與重排緩衝量。排程、序列化、等待 writer 及最終關閉均納入端到端時間。ZIP 單一成員仍由一個 writer 壓縮，增加 producer 不保證更快。

benchmark runner 只量測並行模型。要將 workers 開放給正式 generate／check 等命令，需再依測量結果做獨立實作與驗收。

## 量測流程與正確性

1. 驗證參數、建立計畫及測試專屬目錄。
2. 在計時外準備與驗證 fixture，計算預期筆數、有效／無效數及必要摘要。
3. 每組先暖身，再執行 repeat 次正式量測。不同 worker 組以固定輪替順序交錯重複，減少總是由某一組先受益於快取的偏差，仍完整記錄執行順序。
4. 純計算時間包含 worker 啟動、任務派送、工作與結果合併；fixture 建立與前置檢查不計入。計算階段不輸出資料至終端。
5. 檔案時間包含本次開檔、資料寫入／讀取、壓縮結尾、同步（若啟用）、關閉與發布；fixture 建立與事後正確性掃描不計時。
6. 每次量測後檢查處理筆數與預期結果。寫入檔案需於計時外重新讀取、檢查筆數與內容摘要；此驗證也會影響後續快取，因此不宣稱冷快取比較。
7. 任一案例錯誤時，回報模式與 worker 組並以非零狀態結束，不輸出看似完整的成功報告；stderr 可保留已完成案例摘要，既有報告檔不被覆蓋。
8. 清理測試資料，輸出整合報告。

純計算、檔案操作與端到端測量各有不同範圍，報告需附明確標籤。短於可靠計時範圍的案例標示「樣本過短，請增加 records」，不宣稱極端加速比。

## 報告內容

文字報告先顯示環境與案例說明，再列比較表。JSON 包含 schema_version、環境、有效設定、原始每輪結果、各組摘要及完成狀態，方便日後比較。

| 欄位 | 定義 |
|---|---|
| mode／case／format／layout／sync | 確認比較的是同一工作與輸出語意 |
| requested_workers／effective_workers | 要求與實際啟動的 worker 數 |
| records／queries | 真正處理的字號／樣式呼叫數 |
| seconds | 每輪實際耗時；摘要顯示 min／median／max |
| IDs/s 或 queries/s | 以實際處理量除以時間 |
| raw_MB/s | 原始 bytes／秒，採十進位 MB；只用於有文字資料量的案例 |
| output_bytes／compression_ratio | 實際檔案大小及 output_bytes / raw_bytes |
| allocated_bytes／allocations | 同案例前後 runtime 計數差值，含 worker 與管理成本；不是最高記憶體或 RSS |
| speedup | 同 mode、case、format、layout、sync 的單 worker 中位數時間／本組中位數時間 |
| efficiency | speedup / effective_workers；不保證隨 worker 數增加 |
| valid／invalid／checksum | 正確性計數或內容摘要，不輸出完整字號資料 |

環境至少包含工具版本／commit（可取得時）、Go 版本、GOOS／GOARCH、邏輯 CPU 數、GOMAXPROCS、測試路徑及時間。無法可靠取得的 CPU 型號／檔案系統資訊標為 unknown，不猜測。

分片與單檔不共用 speedup 基準；缺少相同條件的單 worker 結果時顯示 N/A。不同 Go 版本、硬體、工作負載及快取條件的數字不直接判定為優化成果。

CLI 的 runtime 配置統計可能包含背景工作；開發者需要更精確的 B/op、allocs/op 時使用 Go microbenchmark。初版不強制 GC 介入每輪量測，也不把取樣 heap 峰值標成系統最高記憶體。

## 測試檔案與清理

只在 --dir 下建立專屬隨機子目錄，不覆蓋使用者檔案。預設每輪清理已驗證的輸出，避免 repeat 累積空間；keep_files 僅保留成功案例最後一輪並列出路徑。

正常完成、錯誤與可攔截的 Ctrl+C 都會取消任務、等待 worker／writer 結束並清理。強制終止或斷電無法保證清理；可在重跑前自行刪除報告中列出的專屬目錄。報告路徑不可位於準備清理的專屬目錄內。

## 程式結構

```text
internal/benchmark/
  config.go          參數驗證與測試矩陣
  fixtures.go        固定資料與預期結果
  runner.go          暖身、輪次、計時、取消與清理
  compute.go         generate／verify／count／mask
  io.go              disk／read／pipeline
  workers.go         有界批次排程及本地計數合併
  report.go          結果資料、比較與 text／JSON
internal/cli/benchmark.go  CLI 旗標、用途說明與路由
internal/identity/*_bench_test.go  開發用純運算 microbenchmark
internal/idfile/*_bench_test.go    開發用 I/O／壓縮 microbenchmark
```

優先重用 identity 與 idfile；若 sync 或並行批次需要擴充內部 API，維持現有 CLI 預設語意並補正確性測試。benchmark 專用測量與排程放在 internal/benchmark，不污染產品輸出流程。

## 開發用 benchmark 與 profile

延續前版的 CheckDigit、Valid、Random、Count、Mask、Match、文字格式化、ZIP 壓縮與 TXT／ZIP 讀寫測量。testing.B 使用 b.N 以支援 Go 1.22，設定及 fixture 建立不計時，壓縮關閉與檔案發布計時。

```bash
go test ./internal/identity -run '^$' -bench . -benchmem -count=5
go test ./internal/idfile -run '^$' -bench . -benchmem -count=5
```

Make bench 跑純計算、bench-io 跑 I/O，.bench/ 存本機產物並加入 gitignore。CPU／memory profile 選定單一案例執行，不與一般量測混用，也不以 race detector 的執行速度當基準。

## 實作階段

1. runner 與 CPU 模式：加入 benchmark --help、設定、fixture、generate／verify／count／mask、單 worker、text／JSON 與清理骨架。
2. worker 比較：固定批次、有界佇列、輪次交錯、基準及 speedup，驗證無遺漏、無重複、無資料競爭。
3. I/O 與 pipeline：TXT／ZIP、single／sharded、sync、實際檔案驗證、Ctrl+C 與清理。
4. 開發量測及文件：Go microbenchmark、Make 目標、CI 小規模執行與至少五次本機基準，依 profile 提出後續優化方向。

## 驗收與 CI

- 預設 quick 不建立測試檔案；指定模式與旗標組合正確，無效設定在開始測試前失敗。
- workers=1／2／4／8 的總工作量相同；整除／非整除分割、records 少於要求 workers 的邊界都覆蓋，依參數規則回報或執行。
- generate 的固定列舉無遺漏、無重複；verify 的有效／無效數正確；count 的四個固定答案一致；mask 結果符合規則。
- I/O 回讀內容、排序、筆數及摘要正確；分片與單檔分開報告；Flush／Close／Sync／發布失敗、取消時不產生成功結果或殘留 goroutine。
- JSON 可解析，text 單位明確；比例與 speedup 對零時間、過短案例及缺基準有明確處理，無 NaN／Infinity。
- 測試全部使用小規模 fixture，go test -race ./... 及 go vet ./... 通過。
- CI 執行各 CPU 模式、少量 records 的單檔／分片 I/O、兩種 worker 數及 JSON 解析，不以速度數字設通過門檻；microbenchmark 用 -benchtime=1x 驗證可執行。
- 正式比較在固定環境跑至少五次，保留原始每輪資料與設定。測到多 worker 變慢也是有效結果，不以「一定加速」為驗收標準。

## 時間式 CPU 測量擴充（已實作）

- --min_duration：0–10m，每個案例每次暖身／正式量測的 CPU 工作下限。0 沿用固定筆數；非零只支援 CPU 模式。
- 同輪 workers 只建立一次，ready barrier 後共用截止時間；每個 worker 重複其完整分區，無每圈全員屏障。
- --baseline 預設 true；false 不自動加入 1，明確列出的 1 仍可作參考。單檔 I/O 的固定一個 worker 另行處理。
- records 在時間模式為循環資料集大小，記錄實際 processed 與各 worker_passes，在計時外核對計數；採檢查式加總，溢位不發布報告。
- 時間模式依各輪實際吞吐量的中位數計算加速比，不以接近相等的執行時間相除。JSON schema_version=2，measurement 明確區分模式。
- Ctrl+C 與 context 取消仍有效；提供持續工作不代表保證 CPU 100%。新增跨模式、最低時間、取消、無基準、變動工作量及溢位測試。
