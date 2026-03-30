package blockchain

import (
    "bytes"
    "crypto/sha256"
    "encoding/binary"
    "encoding/gob"
    "math/big"
)

// BlockHeader - заголовок блока (80 байт как в Bitcoin)
type BlockHeader struct {
    Version       uint32 // Версия блока (4 байта)
    PrevBlockHash []byte // Хеш предыдущего блока (32 байта)
    MerkleRoot    []byte // Корень дерева Меркла (32 байта)
    Timestamp     uint64 // Время создания (8 байт)
    Bits          uint32 // Сложность (4 байта)
    Nonce         uint64 // Счетчик для Proof-of-Work (8 байт)
    Height        uint64 // Высота блока (8 байт)
    Hash          []byte // Хеш текущего блока (вычисляется)
}

// Block - структура блока
type Block struct {
    Header       BlockHeader
    Transactions []*Transaction
}

// CalculateHash вычисляет хеш заголовка блока
func (b *Block) CalculateHash() []byte {
    data := make([]byte, 0)
    
    versionBytes := make([]byte, 4)
    binary.LittleEndian.PutUint32(versionBytes, b.Header.Version)
    data = append(data, versionBytes...)
    
    data = append(data, b.Header.PrevBlockHash...)
    data = append(data, b.Header.MerkleRoot...)
    
    timeBytes := make([]byte, 8)
    binary.LittleEndian.PutUint64(timeBytes, b.Header.Timestamp)
    data = append(data, timeBytes...)
    
    bitsBytes := make([]byte, 4)
    binary.LittleEndian.PutUint32(bitsBytes, b.Header.Bits)
    data = append(data, bitsBytes...)
    
    nonceBytes := make([]byte, 8)
    binary.LittleEndian.PutUint64(nonceBytes, b.Header.Nonce)
    data = append(data, nonceBytes...)
    
    heightBytes := make([]byte, 8)
    binary.LittleEndian.PutUint64(heightBytes, b.Header.Height)
    data = append(data, heightBytes...)
    
    hash := sha256.Sum256(data)
    return hash[:]
}

// ValidateProofOfWork проверяет, удовлетворяет ли хеш блока требованию сложности
func (b *Block) ValidateProofOfWork() bool {
    var hashInt big.Int
    hashInt.SetBytes(b.Header.Hash)
    
    target := CompactToBig(b.Header.Bits)
    
    return hashInt.Cmp(&target) == -1
}

// Serialize сериализует блок в байты
func (b *Block) Serialize() ([]byte, error) {
    var buf bytes.Buffer
    encoder := gob.NewEncoder(&buf)
    
    if err := encoder.Encode(b); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}

// Deserialize десериализует блок из байт
func (b *Block) Deserialize(data []byte) error {
    buf := bytes.NewBuffer(data)
    decoder := gob.NewDecoder(buf)
    
    return decoder.Decode(b)
}

// SerializeSize возвращает размер блока в байтах
func (b *Block) SerializeSize() int {
    data, _ := b.Serialize()
    return len(data)
}

// CompactToBig преобразует сложность из компактного формата в big.Int
func CompactToBig(compact uint32) big.Int {
    exponent := compact >> 24
    mantissa := compact & 0x007fffff
    
    var target big.Int
    if exponent <= 3 {
        target.SetInt64(int64(mantissa >> (8 * (3 - exponent))))
    } else {
        target.Lsh(big.NewInt(int64(mantissa)), 8*(exponent-3))
    }
    
    return target
}
