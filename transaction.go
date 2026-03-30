package blockchain

import (
    "bytes"
    "crypto/sha256"
    "encoding/gob"
    "fmt"
    "time"
)

// UTXO (Unspent Transaction Output) - непотраченный выход транзакции
type UTXO struct {
    TxID      []byte  // ID транзакции, создавшей этот UTXO
    VOut      uint32  // Индекс выхода в транзакции
    Amount    float64 // Сумма в FISHER
    PubKey    []byte  // Публичный ключ владельца
    Address   []byte  // Адрес получателя
    IsSpent   bool    // Флаг потраченности
    CreatedAt int64   // Время создания
}

// TxInput - вход транзакции (ссылка на UTXO)
type TxInput struct {
    TxID      []byte // ID транзакции, содержащей UTXO
    VOut      uint32 // Индекс выхода в той транзакции
    Signature []byte // Подпись
    PubKey    []byte // Публичный ключ
}

// TxOutput - выход транзакции (создает новый UTXO)
type TxOutput struct {
    Amount  float64 // Сумма
    Address []byte  // Адрес получателя
}

// Transaction - структура транзакции
type Transaction struct {
    Version   uint32
    Inputs    []TxInput
    Outputs   []TxOutput
    LockTime  uint32
    Timestamp int64
}

// NewCoinbaseTX создает новую coinbase транзакцию (награда майнеру)
func NewCoinbaseTX(toAddress []byte, amount float64, data string) (*Transaction, error) {
    if len(data) == 0 {
        data = fmt.Sprintf("Награда за блок %d", time.Now().Unix())
    }

    tx := &Transaction{
        Version:   1,
        Inputs: []TxInput{
            {
                TxID:      make([]byte, 32),
                VOut:      0xFFFFFFFF,
                Signature: []byte(data),
                PubKey:    []byte{},
            },
        },
        Outputs: []TxOutput{
            {
                Amount:  amount,
                Address: toAddress,
            },
        },
        LockTime:  0,
        Timestamp: time.Now().Unix(),
    }

    return tx, nil
}

// Hash вычисляет хеш транзакции (идентификатор TxID)
func (tx *Transaction) Hash() []byte {
    var serialized bytes.Buffer
    encoder := gob.NewEncoder(&serialized)
    encoder.Encode(tx)
    
    hash := sha256.Sum256(serialized.Bytes())
    return hash[:]
}

// IsCoinbase проверяет, является ли транзакция coinbase
func (tx *Transaction) IsCoinbase() bool {
    return len(tx.Inputs) == 1 && len(tx.Inputs[0].TxID) == 0 && tx.Inputs[0].VOut == 0xFFFFFFFF
}

// Serialize сериализует транзакцию в байты
func (tx *Transaction) Serialize() ([]byte, error) {
    var buf bytes.Buffer
    encoder := gob.NewEncoder(&buf)
    
    if err := encoder.Encode(tx); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}

// Deserialize десериализует транзакцию из байт
func (tx *Transaction) Deserialize(data []byte) error {
    buf := bytes.NewBuffer(data)
    decoder := gob.NewDecoder(buf)
    
    return decoder.Decode(tx)
}
