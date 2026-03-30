package state

import (
    "bytes"
    "encoding/json"
    "sync"

    "fisher-blockchain/internal/blockchain"
)

// UTXOSet представляет набор непотраченных выходов
type UTXOSet struct {
    db      Database
    cache   map[string]*blockchain.UTXO
    mu      sync.RWMutex
}

// NewUTXOSet создает новый UTXO набор
func NewUTXOSet(db Database) (*UTXOSet, error) {
    us := &UTXOSet{
        db:    db,
        cache: make(map[string]*blockchain.UTXO),
    }
    
    return us, nil
}

// GetUTXO возвращает UTXO по его идентификатору
func (us *UTXOSet) GetUTXO(txID []byte, vout uint32) (*blockchain.UTXO, error) {
    us.mu.RLock()
    defer us.mu.RUnlock()
    
    key := append(txID, byte(vout))
    
    // Сначала проверяем кэш
    if utxo, ok := us.cache[string(key)]; ok && !utxo.IsSpent {
        return utxo, nil
    }
    
    // Если нет в кэше, ищем в базе
    data, err := us.db.Get(append([]byte("utxo-"), key...))
    if err != nil {
        return nil, fmt.Errorf("UTXO не найден")
    }
    
    var utxo blockchain.UTXO
    if err := json.Unmarshal(data, &utxo); err != nil {
        return nil, err
    }
    
    return &utxo, nil
}

// UpdateWithBlock обновляет UTXO набор после добавления блока
func (us *UTXOSet) UpdateWithBlock(block *blockchain.Block) error {
    us.mu.Lock()
    defer us.mu.Unlock()
    
    for _, tx := range block.Transactions {
        if err := us.updateWithTransaction(tx); err != nil {
            return err
        }
    }
    
    return nil
}

// updateWithTransaction обновляет UTXO набор после добавления транзакции
func (us *UTXOSet) updateWithTransaction(tx *blockchain.Transaction) error {
    // Помечаем входы как потраченные
    for i, in := range tx.Inputs {
        if tx.IsCoinbase() && i == 0 {
            continue
        }
        
        key := append(in.TxID, byte(in.VOut))
        if utxo, ok := us.cache[string(key)]; ok {
            utxo.IsSpent = true
        }
    }
    
    // Добавляем новые UTXO из выходов
    for i, out := range tx.Outputs {
        utxo := &blockchain.UTXO{
            TxID:      tx.Hash(),
            VOut:      uint32(i),
            Amount:    out.Amount,
            Address:   out.Address,
            IsSpent:   false,
            CreatedAt: time.Now().Unix(),
        }
        
        key := append(tx.Hash(), byte(i))
        us.cache[string(key)] = utxo
        
        // Сохраняем в базу
        data, _ := json.Marshal(utxo)
        us.db.Put(append([]byte("utxo-"), key...), data)
    }
    
    return nil
}

// GetBalance возвращает баланс адреса
func (us *UTXOSet) GetBalance(address []byte) (float64, error) {
    us.mu.RLock()
    defer us.mu.RUnlock()
    
    var balance float64
    
    for _, utxo := range us.cache {
        if bytes.Equal(utxo.Address, address) && !utxo.IsSpent {
            balance += utxo.Amount
        }
    }
    
    return balance, nil
}
