package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "sync"
    "syscall"
    "time"
    "strings"
)

// ======================================================
// FISHER PROTOCOL - ОДНОКРАТНАЯ ОТПРАВКА
// 1 раз: 10,000,000,000 FISHER на ваш адрес
// Затем: постоянная обработка транзакций (без новых отправок)
// Ваш адрес: 0x1F51415288f00e50161882A7702D8511208B3Dd8
// ======================================================

const (
    CHAIN_ID          = "FISHER"
    CHAIN_NAME        = "Fisher Protocol"
    BLOCK_TIME        = 6 * time.Second
    NATIVE_CURRENCY   = "FISHER"
    
    // ВАШ АДРЕС
    YOUR_ADDRESS      = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    
    // 🎯 ОДНОКРАТНАЯ ОТПРАВКА - 10,000,000,000 FISHER
    ONE_TIME_AMOUNT   = 10000000000.0
    
    // Параметры
    MAX_TRANSACTIONS  = 10000
    SAVE_INTERVAL     = 100
)

// ======================================================
// СТРУКТУРЫ ДАННЫХ
// ======================================================

// Transaction - структура транзакции
type Transaction struct {
    ID          string    `json:"id"`
    Hash        string    `json:"hash"`
    From        string    `json:"from"`
    To          string    `json:"to"`
    Amount      float64   `json:"amount"`
    Type        string    `json:"type"`        // one_time, processed, system
    Status      string    `json:"status"`      // pending, confirmed, processed
    Timestamp   int64     `json:"timestamp"`
    Block       int64     `json:"block"`
    Processed   bool      `json:"processed"`
    ProcessTime int64     `json:"process_time"`
}

// Block - структура блока
type Block struct {
    Height      int64         `json:"height"`
    Hash        string        `json:"hash"`
    PrevHash    string        `json:"prev_hash"`
    Timestamp   int64         `json:"timestamp"`
    Miner       string        `json:"miner"`
    TxCount     int           `json:"tx_count"`
    Transactions []Transaction `json:"transactions"`
    Processed   bool          `json:"processed"`
    ProcessTime int64         `json:"process_time"`
}

// Account - аккаунт
type Account struct {
    Address     string    `json:"address"`
    Balance     float64   `json:"balance"`
    OneTimeSent bool      `json:"one_time_sent"`
    TxCount     int64     `json:"tx_count"`
    CreatedAt   int64     `json:"created_at"`
    UpdatedAt   int64     `json:"updated_at"`
}

// Stats - статистика
type Stats struct {
    TotalBlocks     int64   `json:"total_blocks"`
    TotalTx         int64   `json:"total_tx"`
    ProcessedTx     int64   `json:"processed_tx"`
    OneTimeAmount   float64 `json:"one_time_amount"`
    CurrentBalance  float64 `json:"current_balance"`
    BlocksPerMinute float64 `json:"blocks_per_minute"`
    TxPerSecond     float64 `json:"tx_per_second"`
    StartTime       string  `json:"start_time"`
    Uptime          string  `json:"uptime"`
}

// OneTimeProcessor - однократный обработчик
type OneTimeProcessor struct {
    mu              sync.RWMutex
    blocks          []*Block
    transactions    []*Transaction
    accounts        map[string]*Account
    stats           *Stats
    isRunning       bool
    oneTimeDone     bool
    startTime       time.Time
    stopChan        chan bool
    blockTicker     *time.Ticker
}

// ======================================================
// ИНИЦИАЛИЗАЦИЯ
// ======================================================

// NewOneTimeProcessor - создает новый обработчик
func NewOneTimeProcessor() *OneTimeProcessor {
    otp := &OneTimeProcessor{
        blocks:       make([]*Block, 0),
        transactions: make([]*Transaction, 0),
        accounts:     make(map[string]*Account),
        stats: &Stats{
            TotalBlocks:     0,
            TotalTx:         0,
            ProcessedTx:      0,
            OneTimeAmount:    0,
            CurrentBalance:   0,
            BlocksPerMinute:  0,
            TxPerSecond:      0,
        },
        oneTimeDone:  false,
        isRunning:    false,
        startTime:    time.Now(),
        stopChan:     make(chan bool),
        blockTicker:  time.NewTicker(BLOCK_TIME),
    }
    
    // Создаем аккаунт для вашего адреса
    otp.accounts[YOUR_ADDRESS] = &Account{
        Address:     YOUR_ADDRESS,
        Balance:     0,
        OneTimeSent: false,
        TxCount:     0,
        CreatedAt:   time.Now().Unix(),
        UpdatedAt:   time.Now().Unix(),
    }
    
    return otp
}

// ======================================================
// ОДНОКРАТНАЯ ОТПРАВКА
// ======================================================

// sendOneTime - отправляет один раз 10,000,000,000 FISHER
func (otp *OneTimeProcessor) sendOneTime() *Transaction {
    fmt.Println("\n🎯 ОДНОКРАТНАЯ ОТПРАВКА 10,000,000,000 FISHER")
    fmt.Printf("   Получатель: %s\n", YOUR_ADDRESS)
    
    // Создаем транзакцию
    tx := &Transaction{
        ID:          otp.generateID("one-time"),
        Hash:        otp.generateHash("one-time-send"),
        From:        "system",
        To:          YOUR_ADDRESS,
        Amount:      ONE_TIME_AMOUNT,
        Type:        "one_time",
        Status:      "confirmed",
        Timestamp:   time.Now().Unix(),
        Block:       0,
        Processed:   false,
        ProcessTime: 0,
    }
    
    // Обновляем баланс
    account := otp.accounts[YOUR_ADDRESS]
    account.Balance += ONE_TIME_AMOUNT
    account.OneTimeSent = true
    account.TxCount++
    account.UpdatedAt = time.Now().Unix()
    
    // Добавляем транзакцию
    otp.mu.Lock()
    otp.transactions = append(otp.transactions, tx)
    otp.stats.OneTimeAmount = ONE_TIME_AMOUNT
    otp.stats.CurrentBalance = account.Balance
    otp.stats.TotalTx++
    otp.oneTimeDone = true
    otp.mu.Unlock()
    
    fmt.Printf("✅ ОДНОКРАТНАЯ ОТПРАВКА ВЫПОЛНЕНА\n")
    fmt.Printf("   Хеш: %s\n", tx.Hash[:20])
    fmt.Printf("   Новый баланс: %.0f FISHER\n", account.Balance)
    
    return tx
}

// ======================================================
// ПОСТОЯННАЯ ОБРАБОТКА ТРАНЗАКЦИЙ
// ======================================================

// processTransaction - обрабатывает одну транзакцию
func (otp *OneTimeProcessor) processTransaction(tx *Transaction) {
    startTime := time.Now()
    
    otp.mu.Lock()
    defer otp.mu.Unlock()
    
    // Имитация обработки
    time.Sleep(100 * time.Millisecond)
    
    tx.Processed = true
    tx.ProcessTime = time.Since(startTime).Milliseconds()
    tx.Status = "processed"
    
    otp.stats.ProcessedTx++
    otp.stats.CurrentBalance = otp.accounts[YOUR_ADDRESS].Balance
    
    fmt.Printf("🔄 ОБРАБОТАНА ТРАНЗАКЦИЯ #%d\n", otp.stats.ProcessedTx)
    fmt.Printf("   Хеш: %s\n", tx.Hash[:16])
    fmt.Printf("   Время обработки: %dms\n", tx.ProcessTime)
}

// processNextBlock - создает и обрабатывает следующий блок
func (otp *OneTimeProcessor) processNextBlock() *Block {
    otp.mu.Lock()
    defer otp.mu.Unlock()
    
    startTime := time.Now()
    
    // Создаем новый блок
    block := &Block{
        Height:      otp.stats.TotalBlocks + 1,
        PrevHash:    otp.getLastBlockHash(),
        Timestamp:   time.Now().Unix(),
        Miner:       YOUR_ADDRESS,
        TxCount:     0,
        Transactions: make([]Transaction, 0),
        Processed:   false,
        ProcessTime: 0,
    }
    
    // Добавляем все непроцессированные транзакции в блок
    for _, tx := range otp.transactions {
        if !tx.Processed && tx.Block == 0 {
            tx.Block = block.Height
            block.Transactions = append(block.Transactions, *tx)
            block.TxCount++
        }
    }
    
    block.Hash = otp.calculateHash(block)
    block.Processed = true
    block.ProcessTime = time.Since(startTime).Milliseconds()
    
    otp.blocks = append(otp.blocks, block)
    otp.stats.TotalBlocks++
    otp.stats.BlocksPerMinute = float64(otp.stats.TotalBlocks) / time.Since(otp.startTime).Minutes()
    otp.stats.TxPerSecond = float64(otp.stats.ProcessedTx) / time.Since(otp.startTime).Seconds()
    
    return block
}

// ======================================================
// ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ
// ======================================================

// generateID - генерирует ID
func (otp *OneTimeProcessor) generateID(prefix string) string {
    data := fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])[:16]
}

// generateHash - генерирует хеш
func (otp *OneTimeProcessor) generateHash(prefix string) string {
    data := fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), otp.stats.TotalTx)
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])
}

// calculateHash - вычисляет хеш блока
func (otp *OneTimeProcessor) calculateHash(block *Block) string {
    data := fmt.Sprintf("%d%s%d%s%d",
        block.Height,
        block.PrevHash,
        block.Timestamp,
        block.Miner,
        block.TxCount)
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])
}

// getLastBlockHash - получает хеш последнего блока
func (otp *OneTimeProcessor) getLastBlockHash() string {
    if len(otp.blocks) == 0 {
        return strings.Repeat("0", 64)
    }
    return otp.blocks[len(otp.blocks)-1].Hash
}

// getBalance - получает баланс
func (otp *OneTimeProcessor) getBalance() float64 {
    otp.mu.RLock()
    defer otp.mu.RUnlock()
    
    account := otp.accounts[YOUR_ADDRESS]
    if account == nil {
        return 0
    }
    return account.Balance
}

// ======================================================
// ЗАПУСК
// ======================================================

// Start - запускает обработчик
func (otp *OneTimeProcessor) Start() {
    otp.mu.Lock()
    if otp.isRunning {
        otp.mu.Unlock()
        return
    }
    otp.isRunning = true
    otp.mu.Unlock()
    
    fmt.Println("\n🚀 ЗАПУСК ОБРАБОТЧИКА")
    fmt.Println("📌 Этап 1: Однократная отправка 10,000,000,000 FISHER")
    fmt.Println("📌 Этап 2: Постоянная обработка транзакций (без новых отправок)")
    
    // Этап 1: Один раз отправляем
    oneTimeTx := otp.sendOneTime()
    
    // Сразу обрабатываем первую транзакцию
    go otp.processTransaction(oneTimeTx)
    
    // Этап 2: Постоянная обработка
    fmt.Println("\n🔄 ЭТАП 2: ПОСТОЯННАЯ ОБРАБОТКА ТРАНЗАКЦИЙ")
    fmt.Printf("   Блоки будут создаваться каждые %v\n", BLOCK_TIME)
    fmt.Printf("   Новых отправок НЕ будет\n")
    
    go func() {
        for {
            select {
            case <-otp.blockTicker.C:
                if !otp.isRunning {
                    return
                }
                
                // Создаем и обрабатываем блок
                block := otp.processNextBlock()
                
                fmt.Printf("\n📦 БЛОК #%d СОЗДАН И ОБРАБОТАН\n", block.Height)
                fmt.Printf("   Хеш: %s\n", block.Hash[:20])
                fmt.Printf("   Транзакций в блоке: %d\n", block.TxCount)
                fmt.Printf("   Время обработки: %dms\n", block.ProcessTime)
                fmt.Printf("   Всего обработано транзакций: %d\n", otp.stats.ProcessedTx)
                fmt.Printf("   Текущий баланс: %.0f FISHER\n", otp.getBalance())
                
            case <-otp.stopChan:
                return
            }
        }
    }()
}

// Stop - останавливает обработчик
func (otp *OneTimeProcessor) Stop() {
    otp.mu.Lock()
    defer otp.mu.Unlock()
    
    if !otp.isRunning {
        return
    }
    
    otp.isRunning = false
    otp.blockTicker.Stop()
    otp.stopChan <- true
    
    fmt.Println("\n📊 ИТОГОВАЯ СТАТИСТИКА")
    fmt.Println(strings.Repeat("=", 50))
    fmt.Printf("Всего блоков: %d\n", otp.stats.TotalBlocks)
    fmt.Printf("Всего транзакций: %d\n", otp.stats.TotalTx)
    fmt.Printf("Обработано транзакций: %d\n", otp.stats.ProcessedTx)
    fmt.Printf("Однократная отправка: %.0f FISHER\n", otp.stats.OneTimeAmount)
    fmt.Printf("Текущий баланс: %.0f FISHER\n", otp.getBalance())
    fmt.Printf("Время работы: %v\n", time.Since(otp.startTime).Round(time.Second))
    fmt.Printf("Блоков в минуту: %.2f\n", otp.stats.BlocksPerMinute)
    fmt.Printf("Транзакций в секунду: %.2f\n", otp.stats.TxPerSecond)
}

// ======================================================
// HTTP API
// ======================================================

func (otp *OneTimeProcessor) StartAPI(port string) {
    http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        otp.mu.RLock()
        json.NewEncoder(w).Encode(otp.stats)
        otp.mu.RUnlock()
    })
    
    http.HandleFunc("/api/balance", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        balance := otp.getBalance()
        json.NewEncoder(w).Encode(map[string]interface{}{
            "address": YOUR_ADDRESS,
            "balance": balance,
            "one_time_sent": otp.oneTimeDone,
        })
    })
    
    http.HandleFunc("/", serveWebInterface)
    
    fmt.Printf("\n🌐 Веб-интерфейс: http://localhost:%s\n", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}

func serveWebInterface(w http.ResponseWriter, r *http.Request) {
    html := `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Fisher Protocol - Обработчик</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { max-width: 800px; margin: 0 auto; }
        .card {
            background: white;
            border-radius: 20px;
            padding: 30px;
            margin-bottom: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
        }
        h1 { color: #333; margin-bottom: 20px; text-align: center; }
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin: 20px 0;
        }
        .stat-card {
            background: #f5f5f5;
            padding: 20px;
            border-radius: 10px;
            text-align: center;
        }
        .stat-value { font-size: 24px; font-weight: bold; color: #667eea; }
        .stat-label { color: #666; margin-top: 5px; }
        .address-box {
            background: #f5f5f5;
            padding: 20px;
            border-radius: 10px;
            margin: 20px 0;
            font-family: monospace;
            word-break: break-all;
        }
        .success { color: #4caf50; font-weight: bold; }
        .warning { color: #ff9800; font-weight: bold; }
        .footer { text-align: center; color: rgba(255,255,255,0.8); margin-top: 20px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="card">
            <h1>Fisher Protocol</h1>
            <p style="text-align: center; color: #666;">Однократная отправка + постоянная обработка</p>
            
            <div class="address-box">
                <strong>Ваш адрес:</strong><br>
                0x1F51415288f00e50161882A7702D8511208B3Dd8
            </div>
            
            <div class="stats-grid" id="stats">
                <div class="stat-card">
                    <div class="stat-value" id="balance">0</div>
                    <div class="stat-label">Баланс FISHER</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value" id="blocks">0</div>
                    <div class="stat-label">Блоков</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value" id="processed">0</div>
                    <div class="stat-label">Обработано</div>
                </div>
            </div>
            
            <div style="text-align: center; padding: 20px; background: #e8f5e9; border-radius: 10px;">
                <div class="success" style="font-size: 18px;">✅ 10,000,000,000 FISHER отправлено 1 раз</div>
                <div style="margin-top: 10px;">🔄 Постоянная обработка транзакций (без новых отправок)</div>
            </div>
        </div>
        
        <div class="footer">
            Fisher Protocol • Однократная отправка + обработка
        </div>
    </div>

    <script>
        async function updateStats() {
            const res = await fetch('/api/balance');
            const data = await res.json();
            
            document.getElementById('balance').textContent = 
                (data.balance || 0).toLocaleString();
        }
        
        setInterval(updateStats, 1000);
        updateStats();
    </script>
</body>
</html>`
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(html))
}

// ======================================================
// MAIN
// ======================================================

func main() {
    fmt.Println("╔══════════════════════════════════════════════════════════════╗")
    fmt.Println("║     🔥 FISHER PROTOCOL - ОБРАБОТЧИК 🔥                       ║")
    fmt.Println("╠══════════════════════════════════════════════════════════════╣")
    fmt.Printf("║  Ваш адрес: %s\n", YOUR_ADDRESS)
    fmt.Printf("║  Этап 1: ОДИН РАЗ → 10,000,000,000 FISHER\n")
    fmt.Printf("║  Этап 2: ПОСТОЯННО → обработка транзакций\n")
    fmt.Println("╚══════════════════════════════════════════════════════════════╝")
    
    // Создаем обработчик
    otp := NewOneTimeProcessor()
    
    // Запускаем API
    go otp.StartAPI("8080")
    
    // Запускаем обработчик
    otp.Start()
    
    // Ожидаем сигнал остановки
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan
    
    otp.Stop()
}
