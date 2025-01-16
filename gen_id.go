package main

import (
    "bufio"
    "flag"
    "fmt"
    "log"
    "math/rand"
    "os"
    "strconv"
    "time"
)

// 英文字母對應值(雖然本程式僅產生身分證字號，不驗證，但保留此map以保持一致性)
var location_map = map[string]string{
    "A": "10", "B": "11", "C": "12", "D": "13", "E": "14", "F": "15", "G": "16", "H": "17",
    "I": "34", "J": "18", "K": "19", "L": "20", "M": "21", "N": "22", "O": "35", "P": "23",
    "Q": "24", "R": "25", "S": "26", "T": "27", "U": "28", "V": "29", "W": "32", "X": "30",
    "Y": "31", "Z": "33",
}

// generateRandomID 產生隨機身分證字號：
// 第1碼為英文字母(代表地區)，
// 第2碼只能為'1'(男)或'2'(女)，
// 接下來第3~第10碼為0~9隨機數字。
func generateRandomID() string {
    // 從 location_map 中隨機挑選一個字母
    keys := make([]string, 0, len(location_map))
    for k := range location_map {
        keys = append(keys, k)
    }

    letter := keys[rand.Intn(len(keys))]

    // 第二碼固定為1或2
    gender := rand.Intn(2) + 1 // 1或2

    // 後8碼隨機產生0-9
    var builder []byte
    builder = append(builder, letter[0])
    builder = append(builder, strconv.Itoa(gender)[0]) // 第二碼為'1'或'2'
    for i := 0; i < 8; i++ {
        d := rand.Intn(10)
        builder = append(builder, strconv.Itoa(d)[0])
    }

    return string(builder)
}

func main() {
    rand.Seed(time.Now().UnixNano())

    countPtr := flag.Int("count", 10, "產生的隨機ID數量，預設為10")
    outputPtr := flag.String("output", "", "指定輸出檔案(若空白則輸出至終端)")

    flag.Usage = func() {
        fmt.Fprintf(flag.CommandLine.Output(), "使用方法：\n")
        fmt.Fprintf(flag.CommandLine.Output(), "  %s [選項]\n\n", os.Args[0])
        fmt.Fprintf(flag.CommandLine.Output(), "用途：\n")
        fmt.Fprintf(flag.CommandLine.Output(), "  此程式用於隨機生成模擬身分證字號，可用於測試或教育用途，非正式用途。\n\n")
        fmt.Fprintf(flag.CommandLine.Output(), "選項：\n")
        fmt.Fprintf(flag.CommandLine.Output(), "  -count  數量      產生的隨機ID數量，預設為10\n")
        fmt.Fprintf(flag.CommandLine.Output(), "  -output 檔案路徑  將輸出寫入指定檔案，若未指定則輸出至終端\n")
        fmt.Fprintf(flag.CommandLine.Output(), "  -help            顯示此幫助資訊\n")
    }

    flag.Parse()

    var outputWriter *bufio.Writer
    var file *os.File
    var err error

    if *outputPtr != "" {
        file, err = os.Create(*outputPtr)
        if err != nil {
            log.Fatal("無法建立輸出檔案：", err)
        }
        defer file.Close()
        outputWriter = bufio.NewWriter(file)
    }

    for i := 0; i < *countPtr; i++ {
        id := generateRandomID()
        line := fmt.Sprintf("%s\n", id)

        if outputWriter != nil {
            outputWriter.WriteString(line)
        } else {
            fmt.Print(line)
        }
    }

    if outputWriter != nil {
        outputWriter.Flush()
    }
}
