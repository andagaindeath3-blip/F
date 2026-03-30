package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "time"
    "strings"
)

// ======================================================
// FISHER PROTOCOL - ТОЛЬКО ПЕРВЫЙ БЛОК
// 1,000,000,000 FISHER на ваш адрес
// Без награды за последующие блоки
// Ваш адрес: 0x1F51415288f00e50161882A7702D8511208B3Dd8
// ======================================================

const (
    CHAIN_ID          = "FISHER"
    CHAIN_NAME        = "Fisher Protocol"
    NATIVE_CURRENCY   = "FISHER"
    
    // ВАШ АДРЕС - 1 МИЛЛИАРД FISHER ПОЙДЕТ СЮДА
    YOUR_ADDRESS      = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    
    // 🎯 1,000,000,000 FISHER - ОДИН МИЛЛИАРД!
    GENESIS_AMOUNT    = 1000000000.0
)

// Block - структура блока
type Block struct {
    Height      int64             `json:"height"`
    Hash        string            `json:"hash"`
    PrevHash    string            `json:"prev_hash"`
    Timestamp   int64             `json:"timestamp"`
    Miner       string            `json:"miner"`
    Nonce       uint64            `json:"nonce"`
    Data        string            `json:"data"`
    Transactions []Transaction    `json:"transactions"`
}

// Transaction - структура транзакции
type Transaction struct {
    Hash      string  `json:"hash"`
    From      string  `json:"from"`
    To        string  `json:"to"`
    Amount    float64 `json:"amount"`
    Type      string  `json:"type"`
    Timestamp int64   `json:"timestamp"`
    Block     int64   `json:"block"`
}

// ======================================================
// ФУНКЦИИ ДЛЯ СОЗДАНИЯ ПЕРВОГО БЛОКА
// ======================================================

// calculateHash - вычисляет хеш блока
func calculateHash(block *Block) string {
    data := fmt.Sprintf("%d%s%d%s%d%s",
        block.Height,
        block.PrevHash,
        block.Timestamp,
        block.Miner,
        block.Nonce,
        block.Data)
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])
}

// createGenesisBlock - создает первый (генезис) блок
func createGenesisBlock() *Block {
    fmt.Println("\n🔨 СОЗДАНИЕ ПЕРВОГО БЛОКА...")
    fmt.Printf("👑 Получатель: %s\n", YOUR_ADDRESS)
    fmt.Printf("💰 Сумма: 1,000,000,000 FISHER\n")
    
    // Создаем транзакцию
    txData := fmt.Sprintf("genesis-tx-%d", time.Now().UnixNano())
    txHash := sha256.Sum256([]byte(txData))
    
    transaction := Transaction{
        Hash:      hex.EncodeToString(txHash[:])[:16],
        From:      "system",
        To:        YOUR_ADDRESS,
        Amount:    GENESIS_AMOUNT,
        Type:      "genesis",
        Timestamp: time.Now().Unix(),
        Block:     0,
    }
    
    // Создаем генезис блок
    genesisBlock := &Block{
        Height:      0,
        PrevHash:    strings.Repeat("0", 64),
        Timestamp:   time.Now().Unix(),
        Miner:       YOUR_ADDRESS,
        Nonce:       0,
        Data:        "Fisher Protocol Genesis Block - First and Only Block",
        Transactions: []Transaction{transaction},
    }
    
    genesisBlock.Hash = calculateHash(genesisBlock)
    
    return genesisBlock
}

// saveGenesisToFile - сохраняет первый блок в файл
func saveGenesisToFile(block *Block, filename string) error {
    data, err := json.MarshalIndent(block, "", "  ")
    if err != nil {
        return err
    }
    
    return ioutil.WriteFile(filename, data, 0644)
}

// displayGenesisInfo - показывает информацию о первом блоке
func displayGenesisInfo(block *Block) {
    fmt.Println("\n╔══════════════════════════════════════════════════════════════╗")
    fmt.Println("║     🎉 ПЕРВЫЙ БЛОК УСПЕШНО СОЗДАН! 🎉                       ║")
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Printf("║  Хеш блока: %s\n", block.Hash[:20])
    fmt.Printf("║  Высота:     %d\n", block.Height)
    fmt.Printf("║  Время:      %s\n", time.Unix(block.Timestamp, 0).Format("2006-01-02 15:04:05"))
    fmt.Printf("║  Майнер:     %s\n", block.Miner[:20])
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Println("║  ТРАНЗАКЦИЯ:                                               ║")
    fmt.Printf("║  От:         system\n")
    fmt.Printf("║  Кому:       %s\n", YOUR_ADDRESS[:20])
    fmt.Printf("║  Сумма:      1,000,000,000 FISHER\n")
    fmt.Printf("║  Тип:        genesis\n")
    fmt.Println("╚══════════════════════════════════════════════════════════════╝")
}

// ======================================================
// ОСНОВНАЯ ФУНКЦИЯ
// ======================================================

func main() {
    fmt.Println("╔══════════════════════════════════════════════════════════════╗")
    fmt.Println("║     🔥 FISHER PROTOCOL - ПЕРВЫЙ БЛОК 🔥                     ║")
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Printf("║  Ваш адрес: %s\n", YOUR_ADDRESS)
    fmt.Printf("║  Сумма:      1,000,000,000 FISHER (ОДИН МИЛЛИАРД!)\n")
    fmt.Println("║  Блоков:     ТОЛЬКО ПЕРВЫЙ БЛОК (без последующих)          ║")
    fmt.Println("╚══════════════════════════════════════════════════════════════╝")
    
    // Создаем первый блок
    genesisBlock := createGenesisBlock()
    
    // Показываем информацию
    displayGenesisInfo(genesisBlock)
    
    // Сохраняем в файлы
    fmt.Println("\n📁 СОХРАНЕНИЕ ФАЙЛОВ...")
    
    err := saveGenesisToFile(genesisBlock, "genesis-block.json")
    if err != nil {
        log.Fatal("❌ Ошибка сохранения:", err)
    }
    fmt.Println("✅ genesis-block.json создан")
    
    // Создаем также простой текстовый файл с информацией
    infoText := fmt.Sprintf(`========================================
FISHER PROTOCOL - GENESIS BLOCK
========================================

CHAIN ID: %s
CHAIN NAME: %s

GENESIS BLOCK HASH: %s
GENESIS TIME: %s

RECIPIENT ADDRESS: %s
AMOUNT: 1,000,000,000 FISHER (ONE BILLION)

========================================
`, CHAIN_ID, CHAIN_NAME, genesisBlock.Hash, time.Unix(genesisBlock.Timestamp, 0).Format(time.RFC3339), YOUR_ADDRESS)
    
    err = ioutil.WriteFile("genesis-info.txt", []byte(infoText), 0644)
    if err != nil {
        log.Fatal("❌ Ошибка сохранения:", err)
    }
    fmt.Println("✅ genesis-info.txt создан")
    
    fmt.Println("\n📊 ИТОГ:")
    fmt.Printf("   На ваш адрес %s зачислено 1,000,000,000 FISHER\n", YOUR_ADDRESS)
    fmt.Println("   Майнинг последующих блоков НЕ ЗАПУЩЕН")
    fmt.Println("   Это ТОЛЬКО первый (генезис) блок")
    
    fmt.Println("\n✨ ГОТОВО! Первый блок с 1,000,000,000 FISHER создан!")
    fmt.Println("📂 Файлы сохранены в текущей директории")
}
