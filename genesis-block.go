package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "os"
    "time"
    "strings"
)

// ======================================================
// FISHER PROTOCOL - ГЕНЕЗИС БЛОК
// Первый блок с выплатой 1,000,000,000 FISHER на ваш кошелек
// Ваш адрес: 0x1F51415288f00e50161882A7702D8511208B3Dd8
// ======================================================

const (
    CHAIN_ID          = "FISHER"
    CHAIN_NAME        = "Fisher Protocol"
    NATIVE_CURRENCY   = "FISHER"
    
    // ВАШ АДРЕС - 1 МИЛЛИАРД FISHER ПОЙДЕТ СЮДА
    YOUR_ADDRESS      = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    
    // 🎯 1,000,000,000 FISHER - ОДИН МИЛЛИАРД!
    GENESIS_REWARD    = 1000000000.0
    
    // Версия
    VERSION           = "1.0.0"
)

// Block - структура блока
type Block struct {
    Height      int64             `json:"height"`
    Hash        string            `json:"hash"`
    PrevHash    string            `json:"prev_hash"`
    Timestamp   int64             `json:"timestamp"`
    Miner       string            `json:"miner"`
    Reward      float64           `json:"reward"`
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

// GenesisConfig - конфигурация генезис блока
type GenesisConfig struct {
    ChainID     string                 `json:"chain_id"`
    ChainName   string                 `json:"chain_name"`
    GenesisTime string                 `json:"genesis_time"`
    InitialHeight int64                `json:"initial_height"`
    Alloc       map[string]float64     `json:"alloc"`
    Params      map[string]interface{} `json:"params"`
}

// ======================================================
// ФУНКЦИИ ДЛЯ СОЗДАНИЯ ГЕНЕЗИС БЛОКА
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

// createGenesisBlock - создает генезис блок
func createGenesisBlock() *Block {
    fmt.Println("\n🔨 СОЗДАНИЕ ГЕНЕЗИС БЛОКА...")
    fmt.Printf("👑 Получатель: %s\n", YOUR_ADDRESS)
    fmt.Printf("💰 Сумма: 1,000,000,000 FISHER\n")
    
    // Создаем транзакцию
    txData := fmt.Sprintf("genesis-tx-%d", time.Now().UnixNano())
    txHash := sha256.Sum256([]byte(txData))
    
    transaction := Transaction{
        Hash:      hex.EncodeToString(txHash[:]),
        From:      "system",
        To:        YOUR_ADDRESS,
        Amount:    GENESIS_REWARD,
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
        Reward:      GENESIS_REWARD,
        Nonce:       0,
        Data:        "Fisher Protocol Genesis Block",
        Transactions: []Transaction{transaction},
    }
    
    genesisBlock.Hash = calculateHash(genesisBlock)
    
    return genesisBlock
}

// saveGenesisToFile - сохраняет генезис блок в файл
func saveGenesisToFile(block *Block, filename string) error {
    data, err := json.MarshalIndent(block, "", "  ")
    if err != nil {
        return err
    }
    
    err = ioutil.WriteFile(filename, data, 0644)
    if err != nil {
        return err
    }
    
    return nil
}

// createGenesisConfig - создает конфигурацию для сети
func createGenesisConfig() *GenesisConfig {
    config := &GenesisConfig{
        ChainID:      CHAIN_ID,
        ChainName:    CHAIN_NAME,
        GenesisTime:  time.Now().Format(time.RFC3339),
        InitialHeight: 1,
        Alloc: map[string]float64{
            YOUR_ADDRESS: GENESIS_REWARD,
        },
        Params: map[string]interface{}{
            "native_currency": NATIVE_CURRENCY,
            "block_time":      "6s",
            "max_validators":  100,
            "version":         VERSION,
        },
    }
    
    return config
}

// saveConfigToFile - сохраняет конфигурацию в файл
func saveConfigToFile(config *GenesisConfig, filename string) error {
    data, err := json.MarshalIndent(config, "", "  ")
    if err != nil {
        return err
    }
    
    err = ioutil.WriteFile(filename, data, 0644)
    if err != nil {
        return err
    }
    
    return nil
}

// displayGenesisInfo - показывает информацию о генезис блоке
func displayGenesisInfo(block *Block) {
    fmt.Println("\n╔══════════════════════════════════════════════════════════════╗")
    fmt.Println("║     🎉 ГЕНЕЗИС БЛОК УСПЕШНО СОЗДАН! 🎉                      ║")
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Printf("║  Хеш блока: %s\n", block.Hash[:20])
    fmt.Printf("║  Высота:     %d\n", block.Height)
    fmt.Printf("║  Время:      %s\n", time.Unix(block.Timestamp, 0).Format("2006-01-02 15:04:05"))
    fmt.Printf("║  Майнер:     %s\n", block.Miner[:20])
    fmt.Printf("║  Награда:    1,000,000,000 FISHER\n")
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
    fmt.Println("║     🔥 FISHER PROTOCOL - ГЕНЕЗИС БЛОК 🔥                    ║")
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Printf("║  Ваш адрес: %s\n", YOUR_ADDRESS)
    fmt.Printf("║  Сумма:      1,000,000,000 FISHER (ОДИН МИЛЛИАРД!)\n")
    fmt.Println("╚══════════════════════════════════════════════════════════════╝")
    
    // Создаем генезис блок
    genesisBlock := createGenesisBlock()
    
    // Показываем информацию
    displayGenesisInfo(genesisBlock)
    
    // Сохраняем в файлы
    fmt.Println("\n📁 СОХРАНЕНИЕ ФАЙЛОВ...")
    
    err := saveGenesisToFile(genesisBlock, "genesis-block.json")
    if err != nil {
        log.Fatal("Ошибка сохранения генезис блока:", err)
    }
    fmt.Println("✅ genesis-block.json создан")
    
    config := createGenesisConfig()
    err = saveConfigToFile(config, "genesis-config.json")
    if err != nil {
        log.Fatal("Ошибка сохранения конфигурации:", err)
    }
    fmt.Println("✅ genesis-config.json создан")
    
    // Создаем также текстовый файл с информацией
    infoFile := `========================================
FISHER PROTOCOL - GENESIS BLOCK
========================================

CHAIN ID: FISHER
CHAIN NAME: Fisher Protocol

GENESIS BLOCK HASH: ` + genesisBlock.Hash + `
GENESIS TIME: ` + time.Unix(genesisBlock.Timestamp, 0).Format("2006-01-02 15:04:05") + `

RECIPIENT ADDRESS: ` + YOUR_ADDRESS + `
AMOUNT: 1,000,000,000 FISHER (ONE BILLION)

========================================
`
    
    err = ioutil.WriteFile("genesis-info.txt", []byte(infoFile), 0644)
    if err != nil {
        log.Fatal("Ошибка сохранения информации:", err)
    }
    fmt.Println("✅ genesis-info.txt создан")
    
    fmt.Println("\n📊 ИТОГ:")
    fmt.Printf("   На ваш адрес %s зачислено 1,000,000,000 FISHER\n", YOUR_ADDRESS)
    fmt.Println("   Файлы сохранены в текущей директории:")
    fmt.Println("   • genesis-block.json  - сам генезис блок")
    fmt.Println("   • genesis-config.json - конфигурация сети")
    fmt.Println("   • genesis-info.txt    - информация в текстовом формате")
    
    fmt.Println("\n✨ ГОТОВО! Первый блок с 1,000,000,000 FISHER создан!")
}
