package main

import (
    "bufio"
    "flag"
    "fmt"
    "log"
    "os"
    "strconv"
    "strings"
)

// 英文字母對應值
var location_map = map[string]string{
    "A": "10", "B": "11", "C": "12", "D": "13", "E": "14", "F": "15", "G": "16", "H": "17",
    "I": "34", "J": "18", "K": "19", "L": "20", "M": "21", "N": "22", "O": "35", "P": "23",
    "Q": "24", "R": "25", "S": "26", "T": "27", "U": "28", "V": "29", "W": "32", "X": "30",
    "Y": "31", "Z": "33",
}

// cid 函式：根據新規則驗證台灣身分證字號
func cid(idn string) bool {
    if len(idn) != 10 {
        return false
    }

    letter := string(idn[0])
    numStr, ok := location_map[letter]
    if !ok {
        return false
    }

    fullNumStr := numStr + idn[1:]
    if len(fullNumStr) != 11 {
        return false
    }

    digits := make([]int, 11)
    for i := 0; i < 11; i++ {
        d, err := strconv.Atoi(string(fullNumStr[i]))
        if err != nil {
            return false
        }
        digits[i] = d
    }

    // sum計算
    sum := digits[0]*1 +
        digits[1]*9 +
        digits[2]*8 +
        digits[3]*7 +
        digits[4]*6 +
        digits[5]*5 +
        digits[6]*4 +
        digits[7]*3 +
        digits[8]*2 +
        digits[9]*1 +
        digits[10]*1

    return sum%10 == 0
}

// generateCombinations 根據*的數量產生對應數字組合
func generateCombinations(count int) []string {
    var results []string
    max := 1
    for i := 0; i < count; i++ {
        max *= 10
    }
    formatStr := "%0" + strconv.Itoa(count) + "d"
    for i := 0; i < max; i++ {
        results = append(results, fmt.Sprintf(formatStr, i))
    }
    return results
}

// replaceAsterisks 將ID中的'*'替換為數字組合
func replaceAsterisks(original, replaceStr string) string {
    var builder strings.Builder
    replaceIndex := 0
    for _, ch := range original {
        if ch == '*' {
            builder.WriteByte(replaceStr[replaceIndex])
            replaceIndex++
        } else {
            builder.WriteRune(ch)
        }
    }
    return builder.String()
}

// 使用者參數
var (
    onlySuccess bool
    onlyFail    bool
    showStatus  bool
)

func printResult(id string, success bool) {
    // 若使用者只想看成功的，且此ID失敗則跳過顯示
    if onlySuccess && !success {
        return
    }

    // 若使用者只想看失敗的，且此ID成功則跳過顯示
    if onlyFail && success {
        return
    }

    // 顯示方式判定
    if showStatus {
        if success {
            fmt.Printf("%s => 驗證成功\n", id)
        } else {
            fmt.Printf("%s => 驗證失敗\n", id)
        }
    } else {
        // 不顯示狀態
        fmt.Println(id)
    }
}

// verifyAndGuessID 對單一ID執行驗證/猜測
func verifyAndGuessID(id string) {
    starCount := strings.Count(id, "*")

    if starCount == 0 {
        // 無*，直接驗證
        success := cid(id)
        printResult(id, success)
    } else {
        // 有*，嘗試所有組合
        combinations := generateCombinations(starCount)
        foundValid := false
        var validIDs []string
        for _, comb := range combinations {
            candidate := replaceAsterisks(id, comb)
            if cid(candidate) {
                foundValid = true
                validIDs = append(validIDs, candidate)
            }
        }

        if foundValid {
            // 多組成功時都列出
            for _, vID := range validIDs {
                printResult(vID, true)
            }
        } else {
            // 無成功組合則顯示失敗狀態
            printResult(id, false)
        }
    }
}

func main() {
    idPtr := flag.String("id", "", "指定單一ID字串進行驗證或猜測")
    idFilePtr := flag.String("id_file", "", "指定包含多行ID字串的檔案路徑")
    flag.BoolVar(&onlySuccess, "only_success", false, "只顯示驗證成功的身分證字號")
    flag.BoolVar(&onlyFail, "only_fail", false, "只顯示驗證失敗的身分證字號")
    flag.BoolVar(&showStatus, "show_status", true, "是否顯示驗證成功/驗證失敗字樣")
    flag.Parse()

    // 若同時指定only_success與only_fail，則以後者為準(或可自行決定邏輯)
    // 下方邏輯若同時指定，則會優先顯示only_fail的行為。
    if onlySuccess && onlyFail {
        onlySuccess = false
    }

    if *idPtr != "" {
        // 對單一ID處理
        verifyAndGuessID(*idPtr)
        os.Exit(0)
    }

    if *idFilePtr != "" {
        // 從檔案逐行讀取ID進行處理
        file, err := os.Open(*idFilePtr)
        if err != nil {
            log.Fatal("無法開啟檔案：", err)
        }
        defer file.Close()

        scanner := bufio.NewScanner(file)
        for scanner.Scan() {
            line := scanner.Text()
            verifyAndGuessID(line)
        }
        if err := scanner.Err(); err != nil {
            log.Fatal("讀取檔案錯誤：", err)
        }
        os.Exit(0)
    }

    // 未指定參數時給予使用說明
    fmt.Println("使用說明：")
    fmt.Println("  --id <ID字串>          對單一ID字串驗證/猜測")
    fmt.Println("  --id_file <檔案路徑>   對檔案內多行ID字串驗證/猜測")
    fmt.Println("  --only_success         只顯示驗證成功的身分證字號")
    fmt.Println("  --only_fail            只顯示驗證失敗的身分證字號")
    fmt.Println("  --show_status=false    不顯示「驗證成功/驗證失敗」字樣，只顯示身分證字號本身")
    fmt.Println("範例：")
    fmt.Println("  go run main.go --id T112663836")
    fmt.Println("  go run main.go --id A123****89 --only_success")
    fmt.Println("  go run main.go --id_file ids.txt --only_fail --show_status=false")
}
