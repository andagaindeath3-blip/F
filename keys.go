package crypto

import (
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "math/big"

    "golang.org/x/crypto/ripemd160"
)

// GenerateKeyPair генерирует новую пару ключей (secp256k1)
func GenerateKeyPair() (*ecdsa.PrivateKey, error) {
    return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// PublicKeyToBytes конвертирует публичный ключ в байты
func PublicKeyToBytes(pubKey *ecdsa.PublicKey) []byte {
    return append(pubKey.X.Bytes(), pubKey.Y.Bytes()...)
}

// Sign подписывает данные приватным ключом
func Sign(privateKey *ecdsa.PrivateKey, data []byte) ([]byte, error) {
    hash := sha256.Sum256(data)
    r, s, err := ecdsa.Sign(rand.Reader, privateKey, hash[:])
    if err != nil {
        return nil, err
    }
    
    signature := append(r.Bytes(), s.Bytes()...)
    return signature, nil
}

// VerifySignature проверяет подпись
func VerifySignature(pubKey *ecdsa.PublicKey, data, signature []byte) bool {
    hash := sha256.Sum256(data)
    r := new(big.Int).SetBytes(signature[:len(signature)/2])
    s := new(big.Int).SetBytes(signature[len(signature)/2:])
    
    return ecdsa.Verify(pubKey, hash[:], r, s)
}

// PublicKeyToAddress конвертирует публичный ключ в адрес
func PublicKeyToAddress(pubKey *ecdsa.PublicKey) string {
    pubKeyBytes := PublicKeyToBytes(pubKey)
    
    // SHA-256 хеш
    sha256Hash := sha256.Sum256(pubKeyBytes)
    
    // RIPEMD-160 хеш
    ripemd160Hasher := ripemd160.New()
    ripemd160Hasher.Write(sha256Hash[:])
    pubKeyHash := ripemd160Hasher.Sum(nil)
    
    // Добавляем версию (0x00 для mainnet)
    versionedPayload := append([]byte{0x00}, pubKeyHash...)
    
    // Контрольная сумма
    firstSHA := sha256.Sum256(versionedPayload)
    secondSHA := sha256.Sum256(firstSHA[:])
    checksum := secondSHA[:4]
    
    // Полный адрес
    address := append(versionedPayload, checksum...)
    
    // Кодируем в base58
    return Base58Encode(address)
}

// Base58 алфавит
const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// Base58Encode кодирует байты в base58
func Base58Encode(input []byte) string {
    x := new(big.Int).SetBytes(input)
    base := big.NewInt(58)
    zero := big.NewInt(0)
    mod := new(big.Int)
    
    var result []byte
    for x.Cmp(zero) != 0 {
        x.DivMod(x, base, mod)
        result = append(result, base58Alphabet[mod.Int64()])
    }
    
    // Добавляем ведущие нули
    for _, b := range input {
        if b != 0 {
            break
        }
        result = append(result, base58Alphabet[0])
    }
    
    // Переворачиваем
    for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
        result[i], result[j] = result[j], result[i]
    }
    
    return string(result)
}
