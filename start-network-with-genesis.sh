#!/bin/bash

echo "╔══════════════════════════════════════════════════════════════╗"
echo "║     🔥 FISHER PROTOCOL - ЗАПУСК СЕТИ С ГЕНЕЗИС БЛОКОМ 🔥   ║"
echo "╠══════════════════════════════════════════════════════════════╣"
echo "║  Ваш адрес: 0x1F51415288f00e50161882A7702D8511208B3Dd8     ║"
echo "║  Начальный баланс: 1,000,000,000 FISHER                     ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo ""

# Проверяем наличие Go
if ! command -v go &> /dev/null; then
    echo "❌ Go не установлен!"
    echo "📥 Установите Go с https://golang.org/dl/"
    exit 1
fi

# Шаг 1: Создаем генезис блок
echo "📦 ШАГ 1: СОЗДАНИЕ ГЕНЕЗИС БЛОКА"
echo "----------------------------------------"
go run genesis-block.go

echo ""
echo "📦 ШАГ 2: ЗАПУСК БЛОКЧЕЙНА"
echo "----------------------------------------"

# Создаем временный Go файл для запуска блокчейна
cat > temp-blockchain.go << 'EOF'
package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "net/http"
    "os"
    "time"
    "strings"
    "sync"

    "github.com/gorilla/mux"
    "github.com/gorilla/handlers"
)

const (
    YOUR_ADDRESS = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    GENESIS_REWARD = 1000000000.0
    BLOCK_REWARD = 10000000.0
    BLOCK_TIME = 6 * time.Second
)

type Block struct {
    Height      int64         `json:"height"`
    Hash        string        `json:"hash"`
    PrevHash    string        `json:"prev_hash"`
    Timestamp   int64         `json:"timestamp"`
    Miner       string        `json:"miner"`
    Reward      float64       `json:"reward"`
    Nonce       uint64        `json:"nonce"`
    Transactions []Transaction `json:"transactions"`
}

type Transaction struct {
    Hash      string  `json:"hash"`
    From      string  `json:"from"`
    To        string  `json:"to"`
    Amount    float64 `json:"amount"`
    Type      string  `json:"type"`
    Timestamp int64   `json:"timestamp"`
    Block     int64   `json:"block"`
}

type Blockchain struct {
    mu            sync.RWMutex
    blocks        []*Block
    height        int64
    isMining      bool
    totalRewards  float64
}

func NewBlockchain() *Blockchain {
    bc := &Blockchain{
        blocks:       make([]*Block, 0),
        height:       0,
        isMining:     false,
        totalRewards: 0,
    }
    
    // Загружаем генезис блок
    data, err := ioutil.ReadFile("genesis-block.json")
    if err != nil {
        log.Fatal("Ошибка загрузки генезис блока:", err)
    }
    
    var genesisBlock Block
    err = json.Unmarshal(data, &genesisBlock)
    if err != nil {
        log.Fatal("Ошибка парсинга генезис блока:", err)
    }
    
    bc.blocks = append(bc.blocks, &genesisBlock)
    bc.height = 0
    bc.totalRewards = GENESIS_REWARD
    
    fmt.Println("✅ Генезис блок загружен")
    fmt.Printf("💰 Начальный баланс: %.0f FISHER на %s\n", GENESIS_REWARD, YOUR_ADDRESS)
    
    return bc
}

func calculateHash(block *Block) string {
    data := fmt.Sprintf("%d%s%d%s%d",
        block.Height,
        block.PrevHash,
        block.Timestamp,
        block.Miner,
        block.Nonce)
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])
}

func (bc *Blockchain) mineBlock() *Block {
    bc.mu.Lock()
    defer bc.mu.Unlock()
    
    newBlock := &Block{
        Height:     bc.height + 1,
        PrevHash:   bc.blocks[len(bc.blocks)-1].Hash,
        Timestamp:  time.Now().Unix(),
        Miner:      YOUR_ADDRESS,
        Reward:     BLOCK_REWARD,
        Nonce:      0,
        Transactions: []Transaction{},
    }
    
    target := strings.Repeat("0", 4)
    for {
        newBlock.Hash = calculateHash(newBlock)
        if strings.HasPrefix(newBlock.Hash, target) {
            break
        }
        newBlock.Nonce++
    }
    
    bc.blocks = append(bc.blocks, newBlock)
    bc.height++
    bc.totalRewards += BLOCK_REWARD
    
    fmt.Printf("⛏️  Блок #%d смайнен | Награда: %.0f FISHER | Всего: %.0f FISHER\n",
        newBlock.Height, BLOCK_REWARD, bc.totalRewards)
    
    return newBlock
}

func (bc *Blockchain) startMining() {
    bc.isMining = true
    ticker := time.NewTicker(BLOCK_TIME)
    go func() {
        for range ticker.C {
            if !bc.isMining {
                return
            }
            bc.mineBlock()
        }
    }()
}

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    blockchain := NewBlockchain()
    blockchain.startMining()
    
    r := mux.NewRouter()
    r.Use(func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Access-Control-Allow-Origin", "*")
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
            next.ServeHTTP(w, r)
        })
    })
    
    r.HandleFunc("/api/blocks", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        blockchain.mu.RLock()
        json.NewEncoder(w).Encode(blockchain.blocks)
        blockchain.mu.RUnlock()
    })
    
    r.HandleFunc("/api/balance", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]float64{
            YOUR_ADDRESS: blockchain.totalRewards,
        })
    })
    
    log.Printf("🌐 Сервер запущен на порту %s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}
EOF

# Скачиваем зависимости
echo "📦 Скачивание зависимостей..."
go mod init temp-network 2>/dev/null
go get github.com/gorilla/mux
go get github.com/gorilla/handlers

# Запускаем блокчейн
echo "🚀 ЗАПУСК БЛОКЧЕЙНА..."
echo "----------------------------------------"
echo "📊 Веб-интерфейс будет доступен по адресу: http://localhost:8080"
echo "----------------------------------------"
echo ""

go run temp-blockchain.go
