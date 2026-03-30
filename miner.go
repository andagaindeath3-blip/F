package mining

import (
    "fmt"
    "math/big"
    "time"

    "fisher-blockchain/internal/blockchain"
    "fisher-blockchain/internal/network"
    "fisher-blockchain/config"
)

// Miner - структура майнера
type Miner struct {
    chain       *blockchain.Blockchain
    p2pServer   *network.P2PServer
    miningAddr  []byte
    config      *config.Config
    running     bool
    stopChan    chan bool
}

// NewMiner создает нового майнера
func NewMiner(chain *blockchain.Blockchain, p2pServer *network.P2PServer, 
    miningAddr []byte, cfg *config.Config) *Miner {
    
    return &Miner{
        chain:      chain,
        p2pServer:  p2pServer,
        miningAddr: miningAddr,
        config:     cfg,
        running:    false,
        stopChan:   make(chan bool),
    }
}

// Start запускает майнинг
func (m *Miner) Start() {
    m.running = true
    fmt.Println("⛏️ Майнинг запущен. Награда идет на адрес:", string(m.miningAddr))
    
    go m.mineLoop()
}

// Stop останавливает майнинг
func (m *Miner) Stop() {
    m.running = false
    m.stopChan <- true
    fmt.Println("⛏️ Майнинг остановлен")
}

// mineLoop основной цикл майнинга
func (m *Miner) mineLoop() {
    for m.running {
        // Создаем шаблон блока
        block, err := m.createBlockTemplate()
        if err != nil {
            time.Sleep(1 * time.Second)
            continue
        }
        
        // Майним блок
        if err := m.mineBlock(block); err != nil {
            continue
        }
        
        // Отправляем блок в сеть
        m.p2pServer.BroadcastBlock(block)
        
        fmt.Printf("✅ Блок #%d найден! Награда: 1 FISHER на %s\n", 
            block.Header.Height, string(m.miningAddr))
    }
}

// createBlockTemplate создает шаблон для нового блока
func (m *Miner) createBlockTemplate() (*blockchain.Block, error) {
    // Получаем последний блок
    tip := m.chain.GetTip()
    
    // Награда за блок - 1 FISHER
    blockReward := 1.0
    
    // Создаем coinbase транзакцию
    coinbaseTx, err := blockchain.NewCoinbaseTX(m.miningAddr, blockReward, 
        fmt.Sprintf("Mined by Fisher at %d", time.Now().Unix()))
    if err != nil {
        return nil, err
    }
    
    // Получаем транзакции из мемпула
    mempoolTxs := m.chain.GetMempoolTransactions()
    
    // Добавляем транзакции в блок
    txs := append([]*blockchain.Transaction{coinbaseTx}, mempoolTxs...)
    
    // Вычисляем корень Меркла
    merkleRoot := blockchain.CalculateMerkleRoot(txs)
    
    // Создаем заголовок блока
    header := blockchain.BlockHeader{
        Version:       1,
        PrevBlockHash: tip,
        MerkleRoot:    merkleRoot,
        Timestamp:     uint64(time.Now().Unix()),
        Bits:          m.config.TargetBits,
        Height:        m.chain.GetHeight() + 1,
    }
    
    block := &blockchain.Block{
        Header:       header,
        Transactions: txs,
    }
    
    return block, nil
}

// mineBlock выполняет Proof-of-Work майнинг
func (m *Miner) mineBlock(block *blockchain.Block) error {
    target := blockchain.CompactToBig(block.Header.Bits)
    var hashInt big.Int
    var hash [32]byte
    
    for nonce := uint64(0); nonce < ^uint64(0); nonce++ {
        select {
        case <-m.stopChan:
            return fmt.Errorf("майнинг остановлен")
        default:
        }
        
        block.Header.Nonce = nonce
        hash = sha256.Sum256(block.Header.Serialize())
        hashInt.SetBytes(hash[:])
        
        if hashInt.Cmp(&target) == -1 {
            block.Header.Hash = hash[:]
            
            // Добавляем блок в блокчейн
            if err := m.chain.AddBlock(block); err != nil {
                return err
            }
            
            return nil
        }
    }
    
    return fmt.Errorf("nonce исчерпан")
}
