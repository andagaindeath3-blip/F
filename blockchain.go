package blockchain

import (
    "bytes"
    "encoding/binary"
    "encoding/json"
    "errors"
    "fmt"
    "sync"
    "time"

    "fisher-blockchain/config"
    "fisher-blockchain/internal/crypto"
)

// Blockchain представляет основную структуру блокчейна
type Blockchain struct {
    mu              sync.RWMutex
    db              Database
    utxoSet         *UTXOSet
    tip             []byte                      // Хеш последнего блока
    height          uint64                      // Высота последнего блока
    config          *config.Config
    mempool         *Mempool
    orphans         map[string]*Block           // Блоки-сироты
}

// NewBlockchain создает новый экземпляр блокчейна
func NewBlockchain(db Database, utxoSet *UTXOSet, cfg *config.Config) (*Blockchain, error) {
    bc := &Blockchain{
        db:              db,
        utxoSet:         utxoSet,
        config:          cfg,
        mempool:         NewMempool(),
        orphans:         make(map[string]*Block),
    }

    // Проверяем, существует ли уже блокчейн
    tip, err := db.Get([]byte("tip"))
    if err == nil && len(tip) > 0 {
        bc.tip = tip
        heightBytes, _ := db.Get([]byte("height"))
        bc.height = binary.BigEndian.Uint64(heightBytes)
        return bc, nil
    }

    // Создаем генезис блок
    if err := bc.createGenesisBlock(); err != nil {
        return nil, fmt.Errorf("ошибка создания генезис блока: %v", err)
    }

    return bc, nil
}

// createGenesisBlock создает генезис блок с наградой на ваш адрес
func (bc *Blockchain) createGenesisBlock() error {
    // Награда за генезис блок - 1,000,000,000 FISHER
    genesisReward := 1000000000.0
    
    // Адрес для награды
    address := []byte("0x1F51415288f00e50161882A7702D8511208B3Dd8")
    
    // Создаем coinbase транзакцию
    coinbaseTx, err := NewCoinbaseTX(address, genesisReward, "Fisher Protocol Genesis Block")
    if err != nil {
        return err
    }

    // Параметры генезис блока
    genesisBlock := &Block{
        Header: BlockHeader{
            Version:       1,
            PrevBlockHash: make([]byte, 32),
            MerkleRoot:    calculateMerkleRoot([]*Transaction{coinbaseTx}),
            Timestamp:     uint64(time.Now().Unix()),
            Bits:          0x1d00ffff,
            Nonce:         2083236893,
            Height:        0,
        },
        Transactions: []*Transaction{coinbaseTx},
    }

    genesisBlock.Header.Hash = genesisBlock.CalculateHash()

    // Сохраняем блок
    if err := bc.saveBlock(genesisBlock); err != nil {
        return err
    }

    // Обновляем UTXO набор
    if err := bc.utxoSet.UpdateWithBlock(genesisBlock); err != nil {
        return err
    }

    bc.tip = genesisBlock.Header.Hash
    bc.height = 0

    return nil
}

// AddBlock добавляет новый блок в блокчейн
func (bc *Blockchain) AddBlock(block *Block) error {
    bc.mu.Lock()
    defer bc.mu.Unlock()

    // Проверяем, существует ли уже блок
    if _, err := bc.db.Get(block.Header.Hash); err == nil {
        return nil // Блок уже существует
    }

    // Валидация блока
    if err := bc.validateBlock(block); err != nil {
        return err
    }

    // Сохраняем блок
    if err := bc.saveBlock(block); err != nil {
        return err
    }

    // Обновляем UTXO набор
    if err := bc.utxoSet.UpdateWithBlock(block); err != nil {
        return err
    }

    // Удаляем транзакции из мемпула
    for _, tx := range block.Transactions {
        if !tx.IsCoinbase() {
            bc.mempool.Remove(tx)
        }
    }

    bc.tip = block.Header.Hash
    bc.height = block.Header.Height

    return nil
}

// validateBlock выполняет валидацию блока
func (bc *Blockchain) validateBlock(block *Block) error {
    // Проверка Proof-of-Work
    if !block.ValidateProofOfWork() {
        return errors.New("блок не прошел проверку Proof-of-Work")
    }

    // Проверка размера блока
    if block.SerializeSize() > bc.config.MaxBlockSize {
        return fmt.Errorf("размер блока (%d) превышает максимальный (%d)", 
            block.SerializeSize(), bc.config.MaxBlockSize)
    }

    // Проверка временной метки
    currentTime := uint64(time.Now().Unix())
    if block.Header.Timestamp > currentTime+bc.config.FutureBlockTime {
        return fmt.Errorf("временная метка блока в будущем")
    }

    // Проверка первой транзакции (должна быть coinbase)
    if len(block.Transactions) == 0 || !block.Transactions[0].IsCoinbase() {
        return errors.New("первая транзакция должна быть coinbase")
    }

    // Проверка корня Меркла
    calculatedMerkleRoot := calculateMerkleRoot(block.Transactions)
    if !bytes.Equal(calculatedMerkleRoot, block.Header.MerkleRoot) {
        return errors.New("неверный корень Меркла")
    }

    // Проверка высоты блока
    if block.Header.Height != bc.height+1 {
        return fmt.Errorf("неверная высота блока: ожидалось %d, получено %d", 
            bc.height+1, block.Header.Height)
    }

    // Проверка предыдущего хеша
    if !bytes.Equal(block.Header.PrevBlockHash, bc.tip) {
        return errors.New("неверный хеш предыдущего блока")
    }

    return nil
}

// GetBalance возвращает баланс адреса
func (bc *Blockchain) GetBalance(address []byte) (float64, error) {
    return bc.utxoSet.GetBalance(address)
}

// GetHeight возвращает текущую высоту блокчейна
func (bc *Blockchain) GetHeight() uint64 {
    bc.mu.RLock()
    defer bc.mu.RUnlock()
    return bc.height
}

// GetTip возвращает хеш последнего блока
func (bc *Blockchain) GetTip() []byte {
    bc.mu.RLock()
    defer bc.mu.RUnlock()
    return bc.tip
}

// saveBlock сохраняет блок в базу данных
func (bc *Blockchain) saveBlock(block *Block) error {
    // Сериализуем блок
    data, err := block.Serialize()
    if err != nil {
        return err
    }

    // Сохраняем блок по хешу
    if err := bc.db.Put(block.Header.Hash, data); err != nil {
        return err
    }

    // Сохраняем индекс по высоте
    heightBytes := make([]byte, 8)
    binary.BigEndian.PutUint64(heightBytes, block.Header.Height)
    if err := bc.db.Put(append([]byte("height-"), heightBytes...), block.Header.Hash); err != nil {
        return err
    }

    // Обновляем tip и height
    bc.tip = block.Header.Hash
    bc.height = block.Header.Height
    
    heightBytes = make([]byte, 8)
    binary.BigEndian.PutUint64(heightBytes, bc.height)
    bc.db.Put([]byte("tip"), bc.tip)
    bc.db.Put([]byte("height"), heightBytes)

    return nil
}
