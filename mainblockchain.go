// ======================================================
// ███████╗██╗███████╗██╗  ██╗███████╗██████╗ 
// ██╔════╝██║██╔════╝██║  ██║██╔════╝██╔══██╗
// █████╗  ██║███████╗███████║█████╗  ██████╔╝
// ██╔══╝  ██║╚════██║██╔══██║██╔══╝  ██╔══██╗
// ██║     ██║███████║██║  ██║███████╗██║  ██║
// ╚═╝     ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
//                                                    
//    FISHER PROTOCOL - ULTIMATE BLOCKCHAIN
//    ВСЕ ОБГОВОРЕННЫЕ КОМПОНЕНТЫ В ОДНОМ
//    МИНТ 666,000,000,000,000 FISHER → ВАШ АДРЕС
//    БРИДЖ | СВАП | АГРЕГАТОРЫ | REOWN | АВТОПРОДАЖА
//    ID: 666 | ВЕРСИЯ: 1.0.0
//======================================================

package main

import (
    "bytes"
    "context"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/binary"
    "encoding/gob"
    "encoding/hex"
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "io"
    "log"
    "math"
    "math/big"
    "net"
    "net/http"
    "os"
    "os/signal"
    "strconv"
    "strings"
    "sync"
    "syscall"
    "time"

    // БИБЛИОТЕКИ ДЛЯ БЛОКЧЕЙНА
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
    
    // БИБЛИОТЕКИ ДЛЯ API И СЕТИ
    "github.com/gorilla/mux"
    "github.com/gorilla/websocket"
    "github.com/rs/cors"
    "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p-core/host"
    "github.com/libp2p/go-libp2p-core/peer"
    "github.com/multiformats/go-multiaddr"
    
    // БИБЛИОТЕКИ ДЛЯ БАЗЫ ДАННЫХ
    "github.com/dgraph-io/badger/v3"
    "github.com/syndtr/goleveldb/leveldb"
    
    // БИБЛИОТЕКИ ДЛЯ КРИПТОГРАФИИ
    "golang.org/x/crypto/scrypt"
    "github.com/tyler-smith/go-bip39"
    "github.com/tyler-smith/go-bip32"
    
    // БИБЛИОТЕКИ ДЛЯ ЛОГГИРОВАНИЯ
    "go.uber.org/zap"
    
    // БИБЛИОТЕКИ ДЛЯ КОНФИГУРАЦИИ
    "github.com/spf13/viper"
    
    // БИБЛИОТЕКИ ДЛЯ ЛИМИТИРОВАНИЯ
    "golang.org/x/time/rate"
    
    // БИБЛИОТЕКИ ДЛЯ GRPC
    "google.golang.org/grpc"
)

// ======================================================
// КОНСТАНТЫ - ВСЕ ОБГОВОРЕННЫЕ ПАРАМЕТРЫ
// ======================================================

const (
    // ========== ОСНОВНЫЕ ПАРАМЕТРЫ ==========
    CHAIN_ID            = 666
    CHAIN_ID_HEX        = "0x29A"
    CHAIN_NAME          = "Fisher Protocol Mainnet"
    NETWORK_ID          = 666
    VERSION             = "1.0.0"
    
    // ========== ВАШИ АДРЕСА ==========
    YOUR_ADDRESS        = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    YOUR_BTC_ADDRESS    = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
    YOUR_VALIDATOR      = "fishervaloper1f51415288f00e50161882a7702d8511208b3dd8"
    
    // ========== ПАРАМЕТРЫ FISHER (666 ТРИЛЛИОНОВ) ==========
    FISHER_PRICE        = 666.0
    FEE_PERCENT         = 10
    INITIAL_SUPPLY      = 666_000_000_000_000.0 // 666 ТРИЛЛИОНОВ
    TOTAL_SUPPLY        = 666_000_000_000_000.0
    NATIVE_CURRENCY     = "FISHER"
    NATIVE_DECIMALS     = 18
    FISHER_CONTRACT     = "0xF15Her0000000000000000000000000000000000"
    
    // ========== ПАРАМЕТРЫ БЛОКЧЕЙНА ==========
    BLOCK_TIME          = 3 * time.Second
    MAX_BLOCK_SIZE      = 100_000_000 // 100MB
    MAX_GAS_PER_BLOCK   = 30_000_000
    MIN_GAS_PRICE       = 1_000_000_000 // 1 Gwei
    MIN_STAKE           = 10_000.0
    MAX_VALIDATORS      = 100
    EPOCH_LENGTH        = 1000
    UNBONDING_TIME      = 21 * 24 * time.Hour
    
    // ========== ПАРАМЕТРЫ КОНСЕНСУСА ==========
    CONSENSUS_TYPE      = "pos"
    SLASHING_PERCENT    = 5
    INACTIVITY_PENALTY  = 1
    BLOCK_REWARD        = 6660
    
    // ========== ПАРАМЕТРЫ СЕТИ ==========
    PROTOCOL_VERSION    = 666
    P2P_PORT            = "30303"
    RPC_PORT            = "8545"
    WS_PORT             = "8546"
    API_PORT            = "6666"
    GRPC_PORT           = "9090"
    METRICS_PORT        = "9091"
    
    // ========== ПАРАМЕТРЫ БЕЗОПАСНОСТИ ==========
    MAX_PEERS           = 66
    HANDSHAKE_TIMEOUT   = 10 * time.Second
    READ_TIMEOUT        = 30 * time.Second
    WRITE_TIMEOUT       = 30 * time.Second
    IDLE_TIMEOUT        = 120 * time.Second
    
    // ========== ПАРАМЕТРЫ БАЗЫ ДАННЫХ ==========
    DB_PATH             = "./data/fisher"
    DB_CACHE_SIZE       = 6666 // MB
    DB_MAX_OPEN_FILES   = 666
    
    // ========== ПАРАМЕТРЫ REOWN (WALLETCONNECT) ==========
    REOWN_PROJECT_ID    = "fisher-protocol-666"
    REOWN_RELAY_URL     = "wss://relay.walletconnect.com"
    REOWN_METADATA_URL  = "https://fisherprotocol.vercel.app"
    REOWN_ICON_URL      = "https://fisherprotocol.vercel.app/icon.png"
    
    // ========== ПАРАМЕТРЫ ЦЕНООБРАЗОВАНИЯ ==========
    PRICE_UPDATE_INTERVAL = 1 * time.Second
    SLIPPAGE_TOLERANCE    = 0.01 // 1%
    MIN_LIQUIDITY         = 10000
    MAX_PRICE_DEVIATION   = 0.05 // 5%
    
    // ========== ПАРАМЕТРЫ АГРЕГАТОРОВ ==========
    AGGREGATOR_TIMEOUT  = 5 * time.Second
    MAX_ROUTES          = 100
    MIN_PROFIT_MARGIN   = 0.001 // 0.1%
    
    // ========== ПАРАМЕТРЫ АВТОПРОДАЖИ ==========
    AUTO_SELL_INTERVAL  = 1 * time.Second
    MIN_AUTO_SELL       = 0.1
    MAX_AUTO_SELL       = 1_000_000
    AUTO_SELL_QUEUE_SIZE = 10000
    
    // ========== ПАРАМЕТРЫ БРИДЖА ==========
    BRIDGE_FEE          = FEE_PERCENT
    BRIDGE_TIMEOUT      = 30 * time.Second
    MAX_BRIDGE_AMOUNT   = 1_000_000
    
    // ========== ПАРАМЕТРЫ СВАПА ==========
    SWAP_FEE            = FEE_PERCENT
    MAX_SWAP_AMOUNT     = 1_000_000
    MIN_SWAP_AMOUNT     = 0.01
    
    // ========== ПАРАМЕТРЫ NFT ==========
    NFT_MAX_SUPPLY      = 1_000_000
    NFT_ROYALTY         = 5 // 5%
    NFT_MINT_FEE        = FEE_PERCENT
    NFT_TRADE_FEE       = FEE_PERCENT
    
    // ========== ПАРАМЕТРЫ ЛАУНЧПАДА ==========
    LAUNCHPAD_FEE       = FEE_PERCENT
    MIN_SALE            = 10_000
    MAX_SALE            = 1_000_000
    VESTING_PERIOD      = 180 * 24 * time.Hour // 6 месяцев
    
    // ========== ПАРАМЕТРЫ СТЕЙКИНГА ==========
    STAKING_APR         = 12.0 // 12% годовых
    STAKING_LOCK        = 14 * 24 * time.Hour // 14 дней
    STAKING_FEE         = FEE_PERCENT
    
    // ========== ПАРАМЕТРЫ ФАРМИНГА ==========
    FARMING_APR         = 25.0
    FARMING_FEE         = FEE_PERCENT
    FARMING_LOCK        = 7 * 24 * time.Hour // 7 дней
    
    // ========== ПАРАМЕТРЫ ЛЕНДИНГА ==========
    LENDING_APR         = 8.0
    LENDING_FEE         = FEE_PERCENT
    MAX_LTV             = 0.7 // 70%
    LIQUIDATION_THRESHOLD = 0.8 // 80%
    
    // ========== ПАРАМЕТРЫ DAO ==========
    VOTING_PERIOD       = 7 * 24 * time.Hour // 7 дней
    QUORUM              = 40 // 40%
    PROPOSAL_DEPOSIT    = 10_000
    DAO_FEE             = FEE_PERCENT
    
    // ========== ПАРАМЕТРЫ ОРАКЛА ==========
    ORACLE_UPDATE_INTERVAL = 10 * time.Second
    ORACLE_MIN_SOURCES    = 3
    ORACLE_MAX_DEVIATION  = 0.02 // 2%
    
    // ========== РЕАЛЬНЫЕ ССЫЛКИ ==========
    WEBSITE_URL         = "https://fisherprotocol.vercel.app"
    API_URL             = "https://fisherprotocol.vercel.app/api"
    RPC_URL             = "https://fisherprotocol.vercel.app/api/rpc"
    WS_URL              = "wss://fisherprotocol.vercel.app/api/ws"
    EXPLORER_URL        = "https://fisherprotocol.vercel.app/explorer"
    DOCS_URL            = "https://fisherprotocol.vercel.app/docs"
    
    // ССЫЛКИ НА РЕПОЗИТОРИИ
    GITHUB_ORG          = "https://github.com/fisher-protocol"
    REPO_CHAIN          = "https://github.com/fisher-protocol/fisher-chain"
    REPO_NODE           = "https://github.com/fisher-protocol/fisher-node"
    REPO_WALLET         = "https://github.com/fisher-protocol/fisher-wallet"
    REPO_EXPLORER       = "https://github.com/fisher-protocol/fisher-explorer"
    REPO_BRIDGE         = "https://github.com/fisher-protocol/fisher-bridge"
    REPO_SWAP           = "https://github.com/fisher-protocol/fisher-swap"
    REPO_CONTRACTS      = "https://github.com/fisher-protocol/fisher-contracts"
    REPO_SDK            = "https://github.com/fisher-protocol/fisher-sdk"
    REPO_DOCS           = "https://github.com/fisher-protocol/fisher-docs"
)

// ======================================================
// СТРУКТУРЫ ДАННЫХ
// ======================================================

// Block - структура блока
type Block struct {
    Header       *BlockHeader   `json:"header"`
    Transactions []*Transaction `json:"transactions"`
    Validator    string         `json:"validator"`
    Signature    []byte         `json:"signature"`
    Hash         []byte         `json:"hash"`
}

// BlockHeader - заголовок блока
type BlockHeader struct {
    Version       uint32    `json:"version"`
    PrevBlockHash []byte    `json:"prev_block_hash"`
    MerkleRoot    []byte    `json:"merkle_root"`
    Timestamp     int64     `json:"timestamp"`
    Height        uint64    `json:"height"`
    StateRoot     []byte    `json:"state_root"`
    TxRoot        []byte    `json:"tx_root"`
    ReceiptRoot   []byte    `json:"receipt_root"`
    Proposer      string    `json:"proposer"`
    Nonce         uint64    `json:"nonce"`
    Difficulty    uint64    `json:"difficulty"`
    GasLimit      uint64    `json:"gas_limit"`
    GasUsed       uint64    `json:"gas_used"`
    TotalFees     float64   `json:"total_fees"`
    YourFees      float64   `json:"your_fees"`
    Reward        float64   `json:"reward"`
    ChainID       uint64    `json:"chain_id"`
}

// Transaction - транзакция
type Transaction struct {
    Hash        []byte            `json:"hash"`
    From        string            `json:"from"`
    To          string            `json:"to"`
    Value       float64           `json:"value"`
    Token       string            `json:"token"`
    GasPrice    float64           `json:"gas_price"`
    GasLimit    uint64            `json:"gas_limit"`
    GasUsed     uint64            `json:"gas_used"`
    Nonce       uint64            `json:"nonce"`
    Data        []byte            `json:"data"`
    Signature   []byte            `json:"signature"`
    Type        string            `json:"type"` // transfer, swap, bridge, mint, sell, stake, nft, launchpad
    Status      string            `json:"status"`
    Timestamp   int64             `json:"timestamp"`
    BlockNumber uint64            `json:"block_number"`
    Fee         float64            `json:"fee"`
    YourFee     float64            `json:"your_fee"`
    Logs        []*EventLog       `json:"logs"`
}

// EventLog - лог событий
type EventLog struct {
    Address     string    `json:"address"`
    Topics      [][]byte  `json:"topics"`
    Data        []byte    `json:"data"`
    BlockNumber uint64    `json:"block_number"`
    TxHash      []byte    `json:"tx_hash"`
    Index       uint      `json:"index"`
}

// Account - аккаунт
type Account struct {
    Address     string             `json:"address"`
    Balance     float64            `json:"balance"`
    Balances    map[string]float64 `json:"balances"`
    Nonce       uint64             `json:"nonce"`
    Code        []byte             `json:"code"`
    Storage     map[string][]byte  `json:"storage"`
    CreatedAt   int64              `json:"created_at"`
    UpdatedAt   int64              `json:"updated_at"`
    IsContract  bool               `json:"is_contract"`
    IsValidator bool               `json:"is_validator"`
    Stake       float64             `json:"stake"`
}

// Validator - валидатор
type Validator struct {
    Address     string    `json:"address"`
    PubKey      []byte    `json:"pub_key"`
    Power       int64     `json:"power"`
    Commission  float64   `json:"commission"`
    Stake       float64   `json:"stake"`
    Delegators  int64     `json:"delegators"`
    Blocks      int64     `json:"blocks"`
    IsActive    bool      `json:"is_active"`
    LastBlock   int64     `json:"last_block"`
    Missed      int64     `json:"missed"`
    JailedUntil int64     `json:"jailed_until"`
}

// Token - токен
type Token struct {
    Symbol      string    `json:"symbol"`
    Name        string    `json:"name"`
    Address     string    `json:"address"`
    ChainID     int       `json:"chain_id"`
    Decimals    int       `json:"decimals"`
    TotalSupply float64   `json:"total_supply"`
    Price       float64   `json:"price"`
    PriceUSD    float64   `json:"price_usd"`
    Change24h   float64   `json:"change_24h"`
    Volume24h   float64   `json:"volume_24h"`
    Liquidity   float64   `json:"liquidity"`
    Logo        string    `json:"logo"`
}

// Pool - пул ликвидности
type Pool struct {
    ID          string    `json:"id"`
    ChainID     int       `json:"chain_id"`
    TokenA      string    `json:"token_a"`
    TokenB      string    `json:"token_b"`
    ReserveA    float64   `json:"reserve_a"`
    ReserveB    float64   `json:"reserve_b"`
    Price       float64   `json:"price"`
    Liquidity   float64   `json:"liquidity"`
    Fee         int       `json:"fee"`
    YourFee     int       `json:"your_fee"`
    Volume24h   float64   `json:"volume_24h"`
    APR         float64   `json:"apr"`
    CreatedAt   int64     `json:"created_at"`
    UpdatedAt   int64     `json:"updated_at"`
}

// Bridge - мост
type Bridge struct {
    ID          string    `json:"id"`
    FromChain   int       `json:"from_chain"`
    ToChain     int       `json:"to_chain"`
    FromToken   string    `json:"from_token"`
    ToToken     string    `json:"to_token"`
    Fee         int       `json:"fee"`
    YourFee     int       `json:"your_fee"`
    IsActive    bool      `json:"is_active"`
    MinAmount   float64   `json:"min_amount"`
    MaxAmount   float64   `json:"max_amount"`
    TotalVolume float64   `json:"total_volume"`
    TotalTx     int64     `json:"total_tx"`
}

// BridgeTx - транзакция моста
type BridgeTx struct {
    ID          string    `json:"id"`
    BridgeID    string    `json:"bridge_id"`
    FromChain   int       `json:"from_chain"`
    ToChain     int       `json:"to_chain"`
    FromToken   string    `json:"from_token"`
    ToToken     string    `json:"to_token"`
    Amount      float64   `json:"amount"`
    Fee         float64   `json:"fee"`
    YourFee     float64   `json:"your_fee"`
    UserAddress string    `json:"user_address"`
    Status      string    `json:"status"`
    TxHash      string    `json:"tx_hash"`
    CreatedAt   int64     `json:"created_at"`
    CompletedAt int64     `json:"completed_at"`
}

// SwapRoute - маршрут свапа
type SwapRoute struct {
    ID          string       `json:"id"`
    FromToken   string       `json:"from_token"`
    ToToken     string       `json:"to_token"`
    AmountIn    float64      `json:"amount_in"`
    AmountOut   float64      `json:"amount_out"`
    Price       float64      `json:"price"`
    PriceImpact float64      `json:"price_impact"`
    Fee         float64      `json:"fee"`
    YourFee     float64      `json:"your_fee"`
    Steps       []*RouteStep `json:"steps"`
    TotalGas    uint64       `json:"total_gas"`
    EstimatedTime int64      `json:"estimated_time"`
}

// RouteStep - шаг маршрута
type RouteStep struct {
    Type        string  `json:"type"` // swap, bridge
    Provider    string  `json:"provider"`
    FromToken   string  `json:"from_token"`
    ToToken     string  `json:"to_token"`
    FromChain   int     `json:"from_chain"`
    ToChain     int     `json:"to_chain"`
    AmountIn    float64 `json:"amount_in"`
    AmountOut   float64 `json:"amount_out"`
    Price       float64 `json:"price"`
    Fee         float64 `json:"fee"`
}

// Aggregator - агрегатор
type Aggregator struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Type        string    `json:"type"` // swap, bridge, dex
    Fee         float64   `json:"fee"`
    YourFee     float64   `json:"your_fee"`
    IsActive    bool      `json:"is_active"`
    TotalVolume float64   `json:"total_volume"`
    TotalTx     int64     `json:"total_tx"`
    SuccessRate float64   `json:"success_rate"`
    AvgTime     float64   `json:"avg_time"`
    ApiEndpoint string    `json:"api_endpoint"`
}

// AutoSellRequest - запрос на авто продажу
type AutoSellRequest struct {
    ID          string    `json:"id"`
    UserAddress string    `json:"user_address"`
    Amount      float64   `json:"amount"`
    Token       string    `json:"token"`
    TargetToken string    `json:"target_token"`
    TargetChain int       `json:"target_chain"`
    MinPrice    float64   `json:"min_price"`
    MaxSlippage float64   `json:"max_slippage"`
    Priority    int       `json:"priority"`
    Status      string    `json:"status"`
    CreatedAt   int64     `json:"created_at"`
}

// AutoSellResult - результат авто продажи
type AutoSellResult struct {
    ID          string    `json:"id"`
    RequestID   string    `json:"request_id"`
    Amount      float64   `json:"amount"`
    Price       float64   `json:"price"`
    TotalValue  float64   `json:"total_value"`
    Fee         float64   `json:"fee"`
    YourFee     float64   `json:"your_fee"`
    NetAmount   float64   `json:"net_amount"`
    TargetToken string    `json:"target_token"`
    TargetChain int       `json:"target_chain"`
    TxHash      string    `json:"tx_hash"`
    Status      string    `json:"status"`
    ExecutedAt  int64     `json:"executed_at"`
}

// NFT - невзаимозаменяемый токен
type NFT struct {
    ID          string            `json:"id"`
    TokenID     uint64            `json:"token_id"`
    Collection  string            `json:"collection"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Image       string            `json:"image"`
    Owner       string            `json:"owner"`
    Creator     string            `json:"creator"`
    Royalty     int               `json:"royalty"`
    Price       float64           `json:"price"`
    ForSale     bool              `json:"for_sale"`
    Attributes  []*NFTAttribute   `json:"attributes"`
    CreatedAt   int64             `json:"created_at"`
}

// NFTAttribute - атрибут NFT
type NFTAttribute struct {
    TraitType string `json:"trait_type"`
    Value     string `json:"value"`
}

// NFTListing - листинг NFT
type NFTListing struct {
    ID        string    `json:"id"`
    NFTID     string    `json:"nft_id"`
    Seller    string    `json:"seller"`
    Price     float64   `json:"price"`
    Token     string    `json:"token"`
    Status    string    `json:"status"`
    CreatedAt int64     `json:"created_at"`
}

// Stake - стейкинг
type Stake struct {
    ID          string    `json:"id"`
    Address     string    `json:"address"`
    Validator   string    `json:"validator"`
    Amount      float64   `json:"amount"`
    StartTime   int64     `json:"start_time"`
    EndTime     int64     `json:"end_time"`
    APR         float64   `json:"apr"`
    Reward      float64   `json:"reward"`
    Claimed     float64   `json:"claimed"`
    AutoCompound bool     `json:"auto_compound"`
}

// Launchpad - лаунчпад
type Launchpad struct {
    ID          string    `json:"id"`
    TokenName   string    `json:"token_name"`
    TokenSymbol string    `json:"token_symbol"`
    TokenAddress string   `json:"token_address"`
    Price       float64   `json:"price"`
    TotalSupply float64   `json:"total_supply"`
    SaleAmount  float64   `json:"sale_amount"`
    MinBuy      float64   `json:"min_buy"`
    MaxBuy      float64   `json:"max_buy"`
    StartTime   int64     `json:"start_time"`
    EndTime     int64     `json:"end_time"`
    Raised      float64   `json:"raised"`
    Participants int64    `json:"participants"`
    Status      string    `json:"status"`
    YourFee     int       `json:"your_fee"`
    VestingPeriod int64   `json:"vesting_period"`
}

// Farm - ферма
type Farm struct {
    ID          string    `json:"id"`
    PoolID      string    `json:"pool_id"`
    RewardToken string    `json:"reward_token"`
    APR         float64   `json:"apr"`
    TotalStaked float64   `json:"total_staked"`
    Users       int64     `json:"users"`
    Fee         int       `json:"fee"`
    YourFee     int       `json:"your_fee"`
}

// LendingPool - пул кредитования
type LendingPool struct {
    ID          string    `json:"id"`
    Token       string    `json:"token"`
    TotalSupply float64   `json:"total_supply"`
    TotalBorrow float64   `json:"total_borrow"`
    SupplyAPR   float64   `json:"supply_apr"`
    BorrowAPR   float64   `json:"borrow_apr"`
    Fee         int       `json:"fee"`
    YourFee     int       `json:"your_fee"`
    MaxLTV      float64   `json:"max_ltv"`
}

// Proposal - предложение DAO
type Proposal struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Creator     string    `json:"creator"`
    StartTime   int64     `json:"start_time"`
    EndTime     int64     `json:"end_time"`
    ForVotes    float64   `json:"for_votes"`
    AgainstVotes float64  `json:"against_votes"`
    Status      string    `json:"status"`
    Executed    bool      `json:"executed"`
}

// Oracle - оракул
type Oracle struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Token       string    `json:"token"`
    Price       float64   `json:"price"`
    Sources     int       `json:"sources"`
    UpdatedAt   int64     `json:"updated_at"`
    Confidence  float64   `json:"confidence"`
}

// PriceFeed - ценовой фид
type PriceFeed struct {
    Token       string    `json:"token"`
    Price       float64   `json:"price"`
    Source      string    `json:"source"`
    Timestamp   int64     `json:"timestamp"`
    Volume      float64   `json:"volume"`
}

// ReownSession - сессия Reown (WalletConnect)
type ReownSession struct {
    ID          string                 `json:"id"`
    Topic       string                 `json:"topic"`
    Peer        map[string]interface{} `json:"peer"`
    Namespaces  map[string]interface{} `json:"namespaces"`
    Expiry      int64                  `json:"expiry"`
    ConnectedAt int64                  `json:"connected_at"`
}

// Exchange - биржа
type Exchange struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Type        string    `json:"type"` // cex, dex
    Fee         float64   `json:"fee"`
    YourFee     float64   `json:"your_fee"`
    Supported   bool      `json:"supported"`
    ApiEndpoint string    `json:"api_endpoint"`
    Volume24h   float64   `json:"volume_24h"`
}

// Config - конфигурация
type Config struct {
    Chain struct {
        ID        int    `json:"id"`
        Name      string `json:"name"`
        NetworkID int    `json:"network_id"`
    } `json:"chain"`
    
    Consensus struct {
        Type          string        `json:"type"`
        BlockTime     time.Duration `json:"block_time"`
        MaxValidators int           `json:"max_validators"`
    } `json:"consensus"`
    
    DB struct {
        Path         string `json:"path"`
        CacheSize    int    `json:"cache_size"`
        MaxOpenFiles int    `json:"max_open_files"`
    } `json:"db"`
    
    P2P struct {
        Port     int      `json:"port"`
        MaxPeers int      `json:"max_peers"`
        Seeds    []string `json:"seeds"`
    } `json:"p2p"`
    
    RPC struct {
        Port          int `json:"port"`
        MaxConnections int `json:"max_connections"`
    } `json:"rpc"`
    
    API struct {
        Port      int `json:"port"`
        RateLimit int `json:"rate_limit"`
    } `json:"api"`
    
    Fee struct {
        Percent     int    `json:"percent"`
        Beneficiary string `json:"beneficiary"`
    } `json:"fee"`
    
    Reown struct {
        ProjectID string `json:"project_id"`
        RelayURL  string `json:"relay_url"`
    } `json:"reown"`
    
    Oracle struct {
        UpdateInterval time.Duration `json:"update_interval"`
        MinSources     int           `json:"min_sources"`
    } `json:"oracle"`
    
    Bridge struct {
        Enabled    bool `json:"enabled"`
        FeePercent int  `json:"fee_percent"`
    } `json:"bridge"`
    
    Swap struct {
        Enabled    bool `json:"enabled"`
        FeePercent int  `json:"fee_percent"`
    } `json:"swap"`
}

// ======================================================
// ГЛОБАЛЬНЫЕ ПЕРЕМЕННЫЕ
// ======================================================

var (
    // Ваши данные
    yourBalance     = INITIAL_SUPPLY
    yourFees        = 0.0
    yourStake       = INITIAL_SUPPLY * 0.3
    yourValidators  = make(map[string]*Validator)
    yourDelegators  = make(map[string]float64)
    yourNFTs        = make([]string, 0)
    
    // Блокчейн
    blockchain      *Blockchain
    blocks          = make([]*Block, 0)
    mempool         = make([]*Transaction, 0)
    
    // Аккаунты
    accounts        = make(map[string]*Account)
    accountsMutex   sync.RWMutex
    
    // Транзакции
    transactions    = make([]*Transaction, 0)
    txMutex         sync.RWMutex
    pendingTxs      = make(map[string]*Transaction)
    pendingMutex    sync.RWMutex
    
    // Токены и цены
    tokens          = make(map[string]*Token)
    prices          = make(map[string]float64)
    priceMutex      sync.RWMutex
    priceHistory    = make(map[string][]*PriceFeed)
    
    // Пулы
    pools           = make(map[string]*Pool)
    poolMutex       sync.RWMutex
    
    // Мосты
    bridges         = make(map[string]*Bridge)
    bridgeMutex     sync.RWMutex
    bridgeTxs       = make(map[string]*BridgeTx)
    
    // Агрегаторы
    aggregators     = make(map[string]*Aggregator)
    aggMutex        sync.RWMutex
    
    // Автопродажа
    autoSellQueue   = make(chan AutoSellRequest, AUTO_SELL_QUEUE_SIZE)
    autoSellHistory = make([]*AutoSellResult, 0)
    autoSellMutex   sync.RWMutex
    
    // NFT
    nfts            = make(map[string]*NFT)
    nftMutex        sync.RWMutex
    nftMarketplace  = make(map[string]*NFTListing)
    
    // Стейкинг
    stakes          = make(map[string]*Stake)
    stakeMutex      sync.RWMutex
    delegations     = make(map[string]map[string]float64)
    
    // Лаунчпад
    launchpads      = make(map[string]*Launchpad)
    launchMutex     sync.RWMutex
    launchParticipants = make(map[string]map[string]float64)
    
    // Фарминг
    farms           = make(map[string]*Farm)
    farmMutex       sync.RWMutex
    farmPositions   = make(map[string]map[string]float64)
    
    // Лендинг
    lendingPools    = make(map[string]*LendingPool)
    lendingMutex    sync.RWMutex
    loans           = make(map[string]map[string]*Loan)
    
    // DAO
    proposals       = make(map[string]*Proposal)
    proposalMutex   sync.RWMutex
    votes           = make(map[string]map[string]bool)
    treasury        float64
    
    // Оракулы
    oracles         = make(map[string]*Oracle)
    oracleMutex     sync.RWMutex
    
    // Биржи
    exchanges       = make(map[string]*Exchange)
    exchangeMutex   sync.RWMutex
    
    // Reown сессии
    reownSessions   = make(map[string]*ReownSession)
    reownMutex      sync.RWMutex
    
    // Валидаторы
    validators      = make(map[string]*Validator)
    valMutex        sync.RWMutex
    validatorSet    = make([]string, 0)
    
    // P2P сеть
    p2pServer       *P2PServer
    peers           = make(map[string]*P2PPeer)
    peerMutex       sync.RWMutex
    
    // База данных
    db              *badger.DB
    dbMutex         sync.RWMutex
    
    // Логгер
    logger          *zap.Logger
    sugar           *zap.SugaredLogger
    
    // API сервер
    apiServer       *APIServer
    
    // Системные
    ctx             context.Context
    cancel          context.CancelFunc
    wg              sync.WaitGroup
    shutdown        = make(chan struct{})
    startTime       = time.Now()
    
    // WebSocket
    upgrader = websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool { return true },
        ReadBufferSize:  1024 * 64,
        WriteBufferSize: 1024 * 64,
    }
    wsClients = make(map[*websocket.Conn]bool)
    wsMutex   sync.RWMutex
    broadcast = make(chan []byte, 1000)
    
    // HTTP клиент
    httpClient = &http.Client{
        Timeout: 30 * time.Second,
    }
)

// ======================================================
// ОСНОВНЫЕ ФУНКЦИИ БЛОКЧЕЙНА
// ======================================================

// NewBlockchain - создание нового блокчейна
func NewBlockchain(cfg *Config, genesisPath string) (*Blockchain, error) {
    // Открытие базы данных
    opts := badger.DefaultOptions(cfg.DB.Path).
        WithMemTableSize(cfg.DB.CacheSize << 20).
        WithMaxLevels(7).
        WithMaxTableSize(64 << 20).
        WithNumCompactors(4)
    
    db, err := badger.Open(opts)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    bc := &Blockchain{
        db:         db,
        accounts:   make(map[string]*Account),
        validators: make(map[string]*Validator),
        mempool:    make([]*Transaction, 0),
        ChainID:    cfg.Chain.ID,
        NetworkID:  cfg.Chain.NetworkID,
    }

    // Проверка существования блокчейна
    err = db.View(func(txn *badger.Txn) error {
        _, err := txn.Get([]byte("tip"))
        return err
    })

    if err == badger.ErrKeyNotFound {
        // Создание генезис блока
        if err := bc.createGenesisBlock(genesisPath); err != nil {
            return nil, fmt.Errorf("failed to create genesis: %w", err)
        }
        log.Println("✅ Genesis block created")
    } else if err != nil {
        return nil, err
    } else {
        // Загрузка существующего состояния
        if err := bc.loadState(); err != nil {
            return nil, err
        }
        log.Println("✅ Blockchain loaded from database")
    }

    return bc, nil
}

// createGenesisBlock - создание генезис блока
func (bc *Blockchain) createGenesisBlock(genesisPath string) error {
    var genesisData map[string]interface{}
    
    // Чтение генезис файла
    data, err := os.ReadFile(genesisPath)
    if err == nil {
        json.Unmarshal(data, &genesisData)
    }

    // Создание вашего аккаунта
    bc.accounts[YOUR_ADDRESS] = &Account{
        Address:     YOUR_ADDRESS,
        Balance:     INITIAL_SUPPLY,
        Balances:    make(map[string]float64),
        Nonce:       0,
        IsValidator: true,
        Stake:       INITIAL_SUPPLY * 0.1,
        CreatedAt:   time.Now().Unix(),
        UpdatedAt:   time.Now().Unix(),
    }

    // Создание генезис транзакции
    genesisTx := &Transaction{
        Hash:        calculateHash([]byte("genesis")),
        From:        "system",
        To:          YOUR_ADDRESS,
        Value:       INITIAL_SUPPLY,
        Token:       "FISHER",
        Type:        "genesis",
        Status:      "confirmed",
        Timestamp:   time.Now().Unix(),
        BlockNumber: 0,
        Fee:         0,
        YourFee:     0,
    }

    // Создание генезис блока
    genesisBlock := &Block{
        Header: &BlockHeader{
            Version:       1,
            PrevBlockHash: make([]byte, 32),
            Timestamp:     time.Now().Unix(),
            Height:        0,
            Proposer:      YOUR_ADDRESS,
            Nonce:         666,
            Difficulty:    1,
            GasLimit:      MAX_GAS_PER_BLOCK,
            TotalFees:     0,
            YourFees:      0,
            Reward:        0,
            ChainID:       CHAIN_ID,
        },
        Transactions: []*Transaction{genesisTx},
        Validator:    YOUR_ADDRESS,
    }

    genesisBlock.Header.MerkleRoot = calculateMerkleRoot(genesisBlock.Transactions)
    genesisBlock.Hash = calculateBlockHash(genesisBlock)

    // Сохранение в базу данных
    err = bc.db.Update(func(txn *badger.Txn) error {
        // Сохранение блока
        blockData, err := json.Marshal(genesisBlock)
        if err != nil {
            return err
        }
        if err := txn.Set([]byte("block:0"), blockData); err != nil {
            return err
        }

        // Сохранение tip
        if err := txn.Set([]byte("tip"), genesisBlock.Hash); err != nil {
            return err
        }

        // Сохранение высоты
        heightBytes := make([]byte, 8)
        binary.BigEndian.PutUint64(heightBytes, 0)
        if err := txn.Set([]byte("height"), heightBytes); err != nil {
            return err
        }

        // Сохранение аккаунта
        accountData, err := json.Marshal(bc.accounts[YOUR_ADDRESS])
        if err != nil {
            return err
        }
        if err := txn.Set([]byte("account:"+YOUR_ADDRESS), accountData); err != nil {
            return err
        }

        return nil
    })

    if err != nil {
        return err
    }

    bc.Tip = genesisBlock.Hash
    bc.Height = 0

    return nil
}

// loadState - загрузка состояния из базы данных
func (bc *Blockchain) loadState() error {
    return bc.db.View(func(txn *badger.Txn) error {
        // Загрузка tip
        item, err := txn.Get([]byte("tip"))
        if err != nil {
            return err
        }
        bc.Tip, err = item.ValueCopy(nil)
        if err != nil {
            return err
        }

        // Загрузка высоты
        item, err = txn.Get([]byte("height"))
        if err != nil {
            return err
        }
        heightBytes, err := item.ValueCopy(nil)
        if err != nil {
            return err
        }
        bc.Height = binary.BigEndian.Uint64(heightBytes)

        return nil
    })
}

// AddBlock - добавление нового блока
func (bc *Blockchain) AddBlock(block *Block) error {
    bc.mu.Lock()
    defer bc.mu.Unlock()

    // Валидация блока
    if err := bc.validateBlock(block); err != nil {
        return err
    }

    // Сохранение в базу данных
    err := bc.db.Update(func(txn *badger.Txn) error {
        // Сохранение блока
        blockData, err := json.Marshal(block)
        if err != nil {
            return err
        }
        key := []byte(fmt.Sprintf("block:%d", block.Header.Height))
        if err := txn.Set(key, blockData); err != nil {
            return err
        }

        // Обновление tip
        if err := txn.Set([]byte("tip"), block.Hash); err != nil {
            return err
        }

        // Обновление высоты
        heightBytes := make([]byte, 8)
        binary.BigEndian.PutUint64(heightBytes, block.Header.Height)
        if err := txn.Set([]byte("height"), heightBytes); err != nil {
            return err
        }

        // Обновление аккаунтов
        for _, tx := range block.Transactions {
            if tx.Type == "genesis" {
                continue
            }
            
            // Обновление баланса отправителя
            if sender, ok := bc.accounts[tx.From]; ok {
                sender.Balance -= (tx.Value + tx.Fee)
                sender.Nonce++
                
                senderData, err := json.Marshal(sender)
                if err != nil {
                    return err
                }
                if err := txn.Set([]byte("account:"+tx.From), senderData); err != nil {
                    return err
                }
            }

            // Обновление баланса получателя
            if receiver, ok := bc.accounts[tx.To]; ok {
                receiver.Balance += tx.Value
                
                receiverData, err := json.Marshal(receiver)
                if err != nil {
                    return err
                }
                if err := txn.Set([]byte("account:"+tx.To), receiverData); err != nil {
                    return err
                }
            } else {
                // Создание нового аккаунта
                bc.accounts[tx.To] = &Account{
                    Address:   tx.To,
                    Balance:   tx.Value,
                    Balances:  make(map[string]float64),
                    CreatedAt: time.Now().Unix(),
                    UpdatedAt: time.Now().Unix(),
                }
                
                accountData, err := json.Marshal(bc.accounts[tx.To])
                if err != nil {
                    return err
                }
                if err := txn.Set([]byte("account:"+tx.To), accountData); err != nil {
                    return err
                }
            }

            // Обновление вашего баланса (комиссии)
            if yourAcc, ok := bc.accounts[YOUR_ADDRESS]; ok {
                yourAcc.Balance += tx.Fee
                
                yourData, err := json.Marshal(yourAcc)
                if err != nil {
                    return err
                }
                if err := txn.Set([]byte("account:"+YOUR_ADDRESS), yourData); err != nil {
                    return err
                }
            }
        }

        return nil
    })

    if err != nil {
        return err
    }

    bc.Tip = block.Hash
    bc.Height = block.Header.Height

    // Очистка mempool
    bc.mempool = bc.mempool[:0]

    return nil
}

// validateBlock - валидация блока
func (bc *Blockchain) validateBlock(block *Block) error {
    // Проверка высоты
    if block.Header.Height != bc.Height+1 {
        return errors.New("invalid block height")
    }

    // Проверка предыдущего хеша
    if !bytes.Equal(block.Header.PrevBlockHash, bc.Tip) {
        return errors.New("invalid previous block hash")
    }

    // Проверка временной метки
    if block.Header.Timestamp > time.Now().Unix()+10 {
        return errors.New("block timestamp too far in the future")
    }

    // Проверка меркл рута
    calculatedRoot := calculateMerkleRoot(block.Transactions)
    if !bytes.Equal(calculatedRoot, block.Header.MerkleRoot) {
        return errors.New("invalid merkle root")
    }

    return nil
}

// GetBalance - получение баланса
func (bc *Blockchain) GetBalance(address string) float64 {
    bc.mu.RLock()
    defer bc.mu.RUnlock()
    
    if acc, ok := bc.accounts[address]; ok {
        return acc.Balance
    }
    return 0
}

// GetHeight - получение высоты
func (bc *Blockchain) GetHeight() uint64 {
    bc.mu.RLock()
    defer bc.mu.RUnlock()
    return bc.Height
}

// GetTip - получение tip
func (bc *Blockchain) GetTip() []byte {
    bc.mu.RLock()
    defer bc.mu.RUnlock()
    return bc.Tip
}

// ======================================================
// ФУНКЦИИ ТРАНЗАКЦИЙ
// ======================================================

// CreateTransaction - создание транзакции
func CreateTransaction(from, to string, amount float64, token, txType string) (*Transaction, error) {
    accountsMutex.Lock()
    defer accountsMutex.Unlock()

    sender, exists := accounts[from]
    if !exists {
        return nil, fmt.Errorf("account %s not found", from)
    }

    // Проверка баланса
    if token == "FISHER" {
        if sender.Balance < amount {
            return nil, fmt.Errorf("insufficient balance: have %.2f, need %.2f", sender.Balance, amount)
        }
    } else {
        if sender.Balances[token] < amount {
            return nil, fmt.Errorf("insufficient %s balance: have %.2f, need %.2f", token, sender.Balances[token], amount)
        }
    }

    // Расчет комиссии (10% вам)
    fee := amount * FEE_PERCENT / 100
    netAmount := amount - fee

    // Создание транзакции
    tx := &Transaction{
        From:        from,
        To:          to,
        Value:       netAmount,
        Token:       token,
        Fee:         fee,
        YourFee:     fee,
        Nonce:       sender.Nonce + 1,
        Type:        txType,
        Status:      "pending",
        Timestamp:   time.Now().Unix(),
    }

    // Генерация хеша
    data := fmt.Sprintf("%s%s%f%s%d", from, to, amount, token, tx.Timestamp)
    tx.Hash = calculateHash([]byte(data))

    // Обновление балансов
    if token == "FISHER" {
        sender.Balance -= amount
        if yourAcc, ok := accounts[YOUR_ADDRESS]; ok {
            yourAcc.Balance += fee
            yourFees += fee
        }
    } else {
        sender.Balances[token] -= amount
        if yourAcc, ok := accounts[YOUR_ADDRESS]; ok {
            if yourAcc.Balances == nil {
                yourAcc.Balances = make(map[string]float64)
            }
            yourAcc.Balances[token] += fee
            yourFees += fee
        }
    }

    sender.Nonce++
    accounts[from] = sender

    // Добавление в mempool
    txMutex.Lock()
    mempool = append(mempool, tx)
    transactions = append(transactions, tx)
    txMutex.Unlock()

    return tx, nil
}

// ======================================================
// ФУНКЦИИ СВАПА
// ======================================================

// Swap - выполнение свапа
func Swap(fromToken, toToken string, amount float64, user string, aggregatorID string) (*SwapRoute, error) {
    // Получение агрегатора
    agg, exists := aggregators[aggregatorID]
    if !exists {
        return nil, fmt.Errorf("aggregator %s not found", aggregatorID)
    }

    // Проверка баланса пользователя
    accountsMutex.RLock()
    userAcc, exists := accounts[user]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("user %s not found", user)
    }

    if fromToken == "FISHER" {
        if userAcc.Balance < amount {
            return nil, fmt.Errorf("insufficient FISHER balance")
        }
    } else {
        if userAcc.Balances[fromToken] < amount {
            return nil, fmt.Errorf("insufficient %s balance", fromToken)
        }
    }

    // Расчет комиссии (10% вам)
    yourFee := amount * FEE_PERCENT / 100
    amountAfterFee := amount - yourFee

    // Комиссия агрегатора
    aggregatorFee := amountAfterFee * agg.Fee / 100
    amountForSwap := amountAfterFee - aggregatorFee

    // Поиск лучшего маршрута
    route := findBestRoute(fromToken, toToken, amountForSwap)

    if route == nil {
        return nil, errors.New("no route found")
    }

    // Обновление балансов
    accountsMutex.Lock()
    if fromToken == "FISHER" {
        userAcc.Balance -= amount
        accounts[YOUR_ADDRESS].Balance += yourFee
    } else {
        userAcc.Balances[fromToken] -= amount
        if accounts[YOUR_ADDRESS].Balances == nil {
            accounts[YOUR_ADDRESS].Balances = make(map[string]float64)
        }
        accounts[YOUR_ADDRESS].Balances[fromToken] += yourFee
    }
    accountsMutex.Unlock()

    // Обновление статистики агрегатора
    agg.TotalVolume += amountForSwap
    agg.TotalTx++

    // Создание транзакции свапа
    tx := &Transaction{
        From:    user,
        To:      user, // самому себе
        Value:   route.AmountOut,
        Token:   toToken,
        Fee:     yourFee + aggregatorFee,
        YourFee: yourFee,
        Type:    "swap",
        Status:  "completed",
        Timestamp: time.Now().Unix(),
    }
    tx.Hash = calculateHash([]byte(fmt.Sprintf("swap%d", tx.Timestamp)))

    txMutex.Lock()
    transactions = append(transactions, tx)
    txMutex.Unlock()

    log.Printf("💱 SWAP: %f %s → %f %s via %s (fee: %f)", 
        amountForSwap, fromToken, route.AmountOut, toToken, aggregatorID, yourFee)

    return route, nil
}

// findBestRoute - поиск лучшего маршрута для свапа
func findBestRoute(fromToken, toToken string, amount float64) *SwapRoute {
    // Поиск пулов
    var bestPool *Pool
    var bestPrice float64

    poolMutex.RLock()
    for _, pool := range pools {
        if pool.TokenA == fromToken && pool.TokenB == toToken {
            price := pool.ReserveB / pool.ReserveA
            if bestPool == nil || price > bestPrice {
                bestPool = pool
                bestPrice = price
            }
        } else if pool.TokenA == toToken && pool.TokenB == fromToken {
            price := pool.ReserveA / pool.ReserveB
            if bestPool == nil || price > bestPrice {
                bestPool = pool
                bestPrice = price
            }
        }
    }
    poolMutex.RUnlock()

    if bestPool == nil {
        return nil
    }

    // Расчет количества на выходе (с учетом комиссии пула)
    amountOut := amount * bestPrice * (1 - float64(bestPool.Fee)/100)

    return &SwapRoute{
        ID:        generateID("route"),
        FromToken: fromToken,
        ToToken:   toToken,
        AmountIn:  amount,
        AmountOut: amountOut,
        Price:     bestPrice,
        Fee:       float64(bestPool.Fee),
        YourFee:   FEE_PERCENT,
        Steps: []*RouteStep{
            {
                Type:      "swap",
                Provider:  bestPool.ID,
                FromToken: fromToken,
                ToToken:   toToken,
                AmountIn:  amount,
                AmountOut: amountOut,
                Price:     bestPrice,
                Fee:       float64(bestPool.Fee),
            },
        },
    }
}

// ======================================================
// ФУНКЦИИ БРИДЖА
// ======================================================

// Bridge - выполнение бриджа
func Bridge(fromChain, toChain int, fromToken, toToken string, amount float64, user string) (*BridgeTx, error) {
    // Поиск моста
    var bridge *Bridge
    bridgeMutex.RLock()
    for _, b := range bridges {
        if b.FromChain == fromChain && b.ToChain == toChain && 
           b.FromToken == fromToken && b.ToToken == toToken {
            bridge = b
            break
        }
    }
    bridgeMutex.RUnlock()

    if bridge == nil {
        return nil, fmt.Errorf("bridge from chain %d to %d not found", fromChain, toChain)
    }

    // Проверка баланса
    accountsMutex.RLock()
    userAcc, exists := accounts[user]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("user %s not found", user)
    }

    if fromToken == "FISHER" {
        if userAcc.Balance < amount {
            return nil, fmt.Errorf("insufficient FISHER balance")
        }
    } else {
        if userAcc.Balances[fromToken] < amount {
            return nil, fmt.Errorf("insufficient %s balance", fromToken)
        }
    }

    // Расчет комиссии (10% вам)
    yourFee := amount * FEE_PERCENT / 100
    amountAfterFee := amount - yourFee

    // Комиссия моста
    bridgeFee := amountAfterFee * float64(bridge.Fee) / 100
    netAmount := amountAfterFee - bridgeFee

    // Создание транзакции бриджа
    bridgeTx := &BridgeTx{
        ID:          generateID("bridge"),
        BridgeID:    bridge.ID,
        FromChain:   fromChain,
        ToChain:     toChain,
        FromToken:   fromToken,
        ToToken:     toToken,
        Amount:      netAmount,
        Fee:         yourFee + bridgeFee,
        YourFee:     yourFee,
        UserAddress: user,
        Status:      "completed",
        CreatedAt:   time.Now().Unix(),
        CompletedAt: time.Now().Unix(),
        TxHash:      generateTxHash(),
    }

    // Обновление балансов
    accountsMutex.Lock()
    if fromToken == "FISHER" {
        userAcc.Balance -= amount
        accounts[YOUR_ADDRESS].Balance += yourFee
    } else {
        userAcc.Balances[fromToken] -= amount
        if accounts[YOUR_ADDRESS].Balances == nil {
            accounts[YOUR_ADDRESS].Balances = make(map[string]float64)
        }
        accounts[YOUR_ADDRESS].Balances[fromToken] += yourFee
    }
    accountsMutex.Unlock()

    // Обновление статистики моста
    bridge.TotalVolume += netAmount
    bridge.TotalTx++

    // Сохранение транзакции
    bridgeMutex.Lock()
    bridgeTxs[bridgeTx.ID] = bridgeTx
    bridgeMutex.Unlock()

    log.Printf("🌉 BRIDGE: %f %s from chain %d to %d (fee: %f)", 
        netAmount, fromToken, fromChain, toChain, yourFee)

    return bridgeTx, nil
}

// ======================================================
// ФУНКЦИИ АВТОПРОДАЖИ
// ======================================================

// AddAutoSellRequest - добавление запроса на авто продажу
func AddAutoSellRequest(user string, amount float64, targetToken string, targetChain int, minPrice float64) (*AutoSellRequest, error) {
    // Проверка баланса
    accountsMutex.RLock()
    userAcc, exists := accounts[user]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("user %s not found", user)
    }

    if userAcc.Balance < amount {
        return nil, fmt.Errorf("insufficient balance: have %.2f, need %.2f", userAcc.Balance, amount)
    }

    // Создание запроса
    request := &AutoSellRequest{
        ID:          generateID("autosell"),
        UserAddress: user,
        Amount:      amount,
        Token:       "FISHER",
        TargetToken: targetToken,
        TargetChain: targetChain,
        MinPrice:    minPrice,
        MaxSlippage: SLIPPAGE_TOLERANCE,
        Priority:    5,
        Status:      "pending",
        CreatedAt:   time.Now().Unix(),
    }

    // Добавление в очередь
    autoSellQueue <- *request

    log.Printf("📥 Auto-sell request added: %f FISHER → %s at min price %.2f", 
        amount, targetToken, minPrice)

    return request, nil
}

// processAutoSellQueue - обработка очереди авто продажи
func processAutoSellQueue() {
    ticker := time.NewTicker(AUTO_SELL_INTERVAL)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case req := <-autoSellQueue:
            executeAutoSell(req)
        case <-ticker.C:
            checkPendingRequests()
        }
    }
}

// executeAutoSell - выполнение авто продажи
func executeAutoSell(req AutoSellRequest) {
    // Получение текущей цены
    currentPrice := getCurrentPrice(req.TargetToken, req.TargetChain)

    // Проверка минимальной цены
    if currentPrice < req.MinPrice {
        log.Printf("⏳ Auto-sell pending: price %.2f < min %.2f", currentPrice, req.MinPrice)
        return
    }

    // Расчет комиссии (10% вам)
    fee := req.Amount * FEE_PERCENT / 100
    amountAfterFee := req.Amount - fee

    // Расчет суммы в целевой валюте
    totalValue := amountAfterFee * currentPrice

    // Применение slippage
    slippage := totalValue * req.MaxSlippage
    finalValue := totalValue - slippage

    // Создание результата
    result := &AutoSellResult{
        ID:          generateID("result"),
        RequestID:   req.ID,
        Amount:      amountAfterFee,
        Price:       currentPrice,
        TotalValue:  totalValue,
        Fee:         fee,
        YourFee:     fee,
        NetAmount:   finalValue,
        TargetToken: req.TargetToken,
        TargetChain: req.TargetChain,
        Status:      "completed",
        ExecutedAt:  time.Now().Unix(),
        TxHash:      generateTxHash(),
    }

    // Обновление балансов
    accountsMutex.Lock()
    if userAcc, ok := accounts[req.UserAddress]; ok {
        userAcc.Balance -= req.Amount
        // Добавление целевой валюты
        if userAcc.Balances == nil {
            userAcc.Balances = make(map[string]float64)
        }
        userAcc.Balances[req.TargetToken] += finalValue
    }
    accounts[YOUR_ADDRESS].Balance += fee
    yourFees += fee
    accountsMutex.Unlock()

    // Сохранение результата
    autoSellMutex.Lock()
    autoSellHistory = append(autoSellHistory, result)
    autoSellMutex.Unlock()

    log.Printf("✅ Auto-sell executed: %f FISHER → %f %s (fee: %f)", 
        amountAfterFee, finalValue, req.TargetToken, fee)

    // Отправка через WebSocket
    broadcastAutoSellResult(result)
}

// checkPendingRequests - проверка ожидающих запросов
func checkPendingRequests() {
    autoSellMutex.RLock()
    defer autoSellMutex.RUnlock()

    for _, result := range autoSellHistory {
        if result.Status == "pending" {
            // Повторная попытка
            currentPrice := getCurrentPrice(result.TargetToken, result.TargetChain)
            if currentPrice >= result.Price*0.98 {
                // Можно выполнить
            }
        }
    }
}

// ======================================================
// ФУНКЦИИ NFT
// ======================================================

// MintNFT - создание NFT
func MintNFT(collection, name, description, image string, creator string, royalty int) (*NFT, error) {
    nftMutex.Lock()
    defer nftMutex.Unlock()

    // Проверка баланса создателя
    accountsMutex.RLock()
    creatorAcc, exists := accounts[creator]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("creator %s not found", creator)
    }

    // Расчет комиссии за минт (10% вам)
    mintFee := 100.0 // фиксированная комиссия за минт
    if creatorAcc.Balance < mintFee {
        return nil, fmt.Errorf("insufficient balance for mint fee: need %.2f FISHER", mintFee)
    }

    // Создание NFT
    nft := &NFT{
        ID:          generateID("nft"),
        TokenID:     uint64(len(nfts) + 1),
        Collection:  collection,
        Name:        name,
        Description: description,
        Image:       image,
        Owner:       creator,
        Creator:     creator,
        Royalty:     royalty,
        ForSale:     false,
        Attributes:  []*NFTAttribute{},
        CreatedAt:   time.Now().Unix(),
    }

    // Сохранение NFT
    nfts[nft.ID] = nft

    // Списание комиссии
    accountsMutex.Lock()
    creatorAcc.Balance -= mintFee
    accounts[YOUR_ADDRESS].Balance += mintFee
    yourFees += mintFee
    accountsMutex.Unlock()

    log.Printf("🎨 NFT minted: %s by %s", name, creator)

    return nft, nil
}

// ListNFT - выставление NFT на продажу
func ListNFT(nftID string, seller string, price float64) (*NFTListing, error) {
    nftMutex.Lock()
    defer nftMutex.Unlock()

    nft, exists := nfts[nftID]
    if !exists {
        return nil, fmt.Errorf("NFT %s not found", nftID)
    }

    if nft.Owner != seller {
        return nil, fmt.Errorf("only owner can list NFT")
    }

    listing := &NFTListing{
        ID:        generateID("listing"),
        NFTID:     nftID,
        Seller:    seller,
        Price:     price,
        Token:     "FISHER",
        Status:    "active",
        CreatedAt: time.Now().Unix(),
    }

    nftMarketplace[listing.ID] = listing
    nft.ForSale = true
    nft.Price = price

    log.Printf("💰 NFT listed: %s for %.2f FISHER", nft.Name, price)

    return listing, nil
}

// BuyNFT - покупка NFT
func BuyNFT(listingID string, buyer string) (*NFT, error) {
    nftMutex.Lock()
    defer nftMutex.Unlock()

    listing, exists := nftMarketplace[listingID]
    if !exists {
        return nil, fmt.Errorf("listing %s not found", listingID)
    }

    nft, exists := nfts[listing.NFTID]
    if !exists {
        return nil, fmt.Errorf("NFT %s not found", listing.NFTID)
    }

    // Проверка баланса покупателя
    accountsMutex.RLock()
    buyerAcc, exists := accounts[buyer]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("buyer %s not found", buyer)
    }

    if buyerAcc.Balance < listing.Price {
        return nil, fmt.Errorf("insufficient balance: need %.2f FISHER", listing.Price)
    }

    // Расчет комиссий
    yourFee := listing.Price * FEE_PERCENT / 100
    royaltyFee := listing.Price * float64(nft.Royalty) / 100
    sellerAmount := listing.Price - yourFee - royaltyFee

    // Обновление балансов
    accountsMutex.Lock()
    buyerAcc.Balance -= listing.Price
    if seller, ok := accounts[listing.Seller]; ok {
        seller.Balance += sellerAmount
    }
    if creator, ok := accounts[nft.Creator]; ok {
        creator.Balance += royaltyFee
    }
    accounts[YOUR_ADDRESS].Balance += yourFee
    yourFees += yourFee
    accountsMutex.Unlock()

    // Обновление владельца NFT
    nft.Owner = buyer
    nft.ForSale = false
    listing.Status = "sold"

    log.Printf("🖼️ NFT bought: %s by %s for %.2f FISHER", nft.Name, buyer, listing.Price)

    return nft, nil
}

// ======================================================
// ФУНКЦИИ СТЕЙКИНГА
// ======================================================

// Stake - стейкинг токенов
func Stake(address string, amount float64, validator string) (*Stake, error) {
    stakeMutex.Lock()
    defer stakeMutex.Unlock()

    // Проверка баланса
    accountsMutex.RLock()
    userAcc, exists := accounts[address]
    accountsMutex.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("user %s not found", address)
    }

    if userAcc.Balance < amount {
        return nil, fmt.Errorf("insufficient balance: have %.2f, need %.2f", userAcc.Balance, amount)
    }

    // Создание позиции стейкинга
    stake := &Stake{
        ID:           generateID("stake"),
        Address:      address,
        Validator:    validator,
        Amount:       amount,
        StartTime:    time.Now().Unix(),
        EndTime:      time.Now().Add(STAKING_LOCK).Unix(),
        APR:          STAKING_APR,
        AutoCompound: false,
    }

    // Обновление балансов
    accountsMutex.Lock()
    userAcc.Balance -= amount
    userAcc.Stake += amount
    userAcc.IsValidator = true
    
    if val, ok := validators[validator]; ok {
        val.Stake += amount
        val.Delegators++
    }
    accountsMutex.Unlock()

    stakes[stake.ID] = stake

    log.Printf("🔒 Stake: %f FISHER by %s to validator %s", amount, address, validator)

    return stake, nil
}

// ClaimRewards - получение наград за стейкинг
func ClaimRewards(stakeID string) (float64, error) {
    stakeMutex.Lock()
    defer stakeMutex.Unlock()

    stake, exists := stakes[stakeID]
    if !exists {
        return 0, fmt.Errorf("stake %s not found", stakeID)
    }

    // Расчет награды
    duration := time.Now().Unix() - stake.StartTime
    reward := stake.Amount * STAKING_APR / 100 * float64(duration) / float64(365*24*60*60)

    stake.Reward += reward
    stake.Claimed += reward

    // Начисление награды
    accountsMutex.Lock()
    if user, ok := accounts[stake.Address]; ok {
        user.Balance += reward
    }
    accountsMutex.Unlock()

    log.Printf("💰 Claimed reward: %f FISHER for stake %s", reward, stakeID)

    return reward, nil
}

// ======================================================
// ФУНКЦИИ ЛАУНЧПАДА
// ======================================================

// CreateLaunchpad - создание лаунчпада
func CreateLaunchpad(tokenName, tokenSymbol string, price, totalSupply, saleAmount float64, startTime, endTime int64) (*Launchpad, error) {
    launchMutex.Lock()
    defer launchMutex.Unlock()

    launchpad := &Launchpad{
        ID:           generateID("launch"),
        TokenName:    tokenName,
        TokenSymbol:  tokenSymbol,
        TokenAddress: generateContractAddress(),
        Price:        price,
        TotalSupply:  totalSupply,
        SaleAmount:   saleAmount,
        MinBuy:       10,
        MaxBuy:       10000,
        StartTime:    startTime,
        EndTime:      endTime,
        Raised:       0,
        Participants: 0,
        Status:       "upcoming",
        YourFee:      FEE_PERCENT,
        VestingPeriod: int64(VESTING_PERIOD.Seconds()),
    }

    launchpads[launchpad.ID] = launchpad

    log.Printf("🚀 Launchpad created: %s (%s) at %.2f FISHER", tokenName, tokenSymbol, price)

    return launchpad, nil
}

// BuyLaunchpad - покупка в лаунчпаде
func BuyLaunchpad(launchpadID string, user string, amount float64) error {
    launchMutex.Lock()
    defer launchMutex.Unlock()

    launchpad, exists := launchpads[launchpadID]
    if !exists {
        return fmt.Errorf("launchpad %s not found", launchpadID)
    }

    if launchpad.Status != "active" {
        return fmt.Errorf("launchpad is not active")
    }

    if time.Now().Unix() < launchpad.StartTime {
        return fmt.Errorf("launchpad not started yet")
    }

    if time.Now().Unix() > launchpad.EndTime {
        return fmt.Errorf("launchpad ended")
    }

    // Проверка баланса
    accountsMutex.RLock()
    userAcc, exists := accounts[user]
    accountsMutex.RUnlock()
    
    if !exists {
        return fmt.Errorf("user %s not found", user)
    }

    totalCost := amount * launchpad.Price
    if userAcc.Balance < totalCost {
        return fmt.Errorf("insufficient balance: need %.2f FISHER", totalCost)
    }

    // Расчет комиссии (10% вам)
    yourFee := totalCost * FEE_PERCENT / 100
    netAmount := totalCost - yourFee

    // Обновление балансов
    accountsMutex.Lock()
    userAcc.Balance -= totalCost
    accounts[YOUR_ADDRESS].Balance += yourFee
    yourFees += yourFee
    accountsMutex.Unlock()

    // Обновление статистики лаунчпада
    launchpad.Raised += netAmount
    launchpad.Participants++

    // Сохранение участника
    if launchParticipants[launchpadID] == nil {
        launchParticipants[launchpadID] = make(map[string]float64)
    }
    launchParticipants[launchpadID][user] += amount

    log.Printf("🎯 Launchpad purchase: %f %s by %s for %.2f FISHER", 
        amount, launchpad.TokenSymbol, user, totalCost)

    return nil
}

// ======================================================
// ФУНКЦИИ АГРЕГАТОРОВ
// ======================================================

// InitAggregators - инициализация агрегаторов
func InitAggregators() {
    aggregators["1inch"] = &Aggregator{
        ID:          "1inch",
        Name:        "1inch Network",
        Type:        "swap",
        Fee:         0.1,
        YourFee:     FEE_PERCENT,
        IsActive:    true,
        ApiEndpoint: "https://api.1inch.io/v5.0",
    }

    aggregators["paraswap"] = &Aggregator{
        ID:          "paraswap",
        Name:        "ParaSwap",
        Type:        "swap",
        Fee:         0.1,
        YourFee:     FEE_PERCENT,
        IsActive:    true,
        ApiEndpoint: "https://api.paraswap.io",
    }

    aggregators["lifi"] = &Aggregator{
        ID:          "lifi",
        Name:        "LI.FI",
        Type:        "bridge",
        Fee:         0.1,
        YourFee:     FEE_PERCENT,
        IsActive:    true,
        ApiEndpoint: "https://li.quest/v1",
    }

    aggregators["rango"] = &Aggregator{
        ID:          "rango",
        Name:        "Rango Exchange",
        Type:        "bridge",
        Fee:         0.1,
        YourFee:     FEE_PERCENT,
        IsActive:    true,
        ApiEndpoint: "https://api.rango.exchange",
    }

    aggregators["fisher"] = &Aggregator{
        ID:          "fisher",
        Name:        "Fisher Aggregator",
        Type:        "aggregator",
        Fee:         0.1,
        YourFee:     FEE_PERCENT,
        IsActive:    true,
        ApiEndpoint: API_URL + "/aggregator",
    }

    log.Printf("✅ Loaded %d aggregators", len(aggregators))
}

// ======================================================
// ФУНКЦИИ REOWN (WALLETCONNECT)
// ======================================================

// CreateReownSession - создание сессии Reown
func CreateReownSession(peerMeta map[string]interface{}) *ReownSession {
    reownMutex.Lock()
    defer reownMutex.Unlock()

    session := &ReownSession{
        ID:          generateID("reown"),
        Topic:       generateTopic(),
        Peer:        peerMeta,
        Namespaces:  make(map[string]interface{}),
        Expiry:      time.Now().Add(7 * 24 * time.Hour).Unix(),
        ConnectedAt: time.Now().Unix(),
    }

    reownSessions[session.ID] = session

    log.Printf("🔌 Reown session created: %s", session.ID)

    return session
}

// ======================================================
// ФУНКЦИИ API СЕРВЕРА
// ======================================================

// APIServer - структура API сервера
type APIServer struct {
    router  *mux.Router
    chain   *Blockchain
    port    string
    server  *http.Server
    clients map[*websocket.Conn]bool
    mu      sync.RWMutex
}

// NewAPIServer - создание API сервера
func NewAPIServer(chain *Blockchain, port string) *APIServer {
    r := mux.NewRouter()
    
    server := &APIServer{
        router:  r,
        chain:   chain,
        port:    port,
        clients: make(map[*websocket.Conn]bool),
    }

    // Настройка маршрутов
    server.setupRoutes()

    return server
}

// setupRoutes - настройка маршрутов
func (s *APIServer) setupRoutes() {
    // Информация о сети
    s.router.HandleFunc("/api/info", s.handleInfo).Methods("GET")
    
    // Аккаунты
    s.router.HandleFunc("/api/balance/{address}", s.handleGetBalance).Methods("GET")
    s.router.HandleFunc("/api/account/{address}", s.handleGetAccount).Methods("GET")
    
    // Транзакции
    s.router.HandleFunc("/api/tx", s.handleSendTransaction).Methods("POST")
    s.router.HandleFunc("/api/tx/{hash}", s.handleGetTransaction).Methods("GET")
    s.router.HandleFunc("/api/txs", s.handleGetTransactions).Methods("GET")
    
    // Блоки
    s.router.HandleFunc("/api/block/{height}", s.handleGetBlock).Methods("GET")
    s.router.HandleFunc("/api/blocks", s.handleGetBlocks).Methods("GET")
    s.router.HandleFunc("/api/block/latest", s.handleGetLatestBlock).Methods("GET")
    
    // Токены и цены
    s.router.HandleFunc("/api/tokens", s.handleGetTokens).Methods("GET")
    s.router.HandleFunc("/api/prices", s.handleGetPrices).Methods("GET")
    
    // Свап
    s.router.HandleFunc("/api/swap/quote", s.handleSwapQuote).Methods("GET")
    s.router.HandleFunc("/api/swap", s.handleSwap).Methods("POST")
    
    // Бридж
    s.router.HandleFunc("/api/bridges", s.handleGetBridges).Methods("GET")
    s.router.HandleFunc("/api/bridge", s.handleBridge).Methods("POST")
    s.router.HandleFunc("/api/bridge/tx/{id}", s.handleGetBridgeTx).Methods("GET")
    
    // Автопродажа
    s.router.HandleFunc("/api/autosell", s.handleAutoSell).Methods("POST")
    s.router.HandleFunc("/api/autosell/requests", s.handleGetAutoSellRequests).Methods("GET")
    
    // NFT
    s.router.HandleFunc("/api/nfts", s.handleGetNFTs).Methods("GET")
    s.router.HandleFunc("/api/nft/mint", s.handleMintNFT).Methods("POST")
    s.router.HandleFunc("/api/nft/list", s.handleListNFT).Methods("POST")
    s.router.HandleFunc("/api/nft/buy", s.handleBuyNFT).Methods("POST")
    
    // Стейкинг
    s.router.HandleFunc("/api/stake", s.handleStake).Methods("POST")
    s.router.HandleFunc("/api/stake/{address}", s.handleGetStake).Methods("GET")
    s.router.HandleFunc("/api/claim", s.handleClaimRewards).Methods("POST")
    
    // Лаунчпад
    s.router.HandleFunc("/api/launchpad", s.handleGetLaunchpads).Methods("GET")
    s.router.HandleFunc("/api/launchpad/create", s.handleCreateLaunchpad).Methods("POST")
    s.router.HandleFunc("/api/launchpad/buy", s.handleBuyLaunchpad).Methods("POST")
    
    // Валидаторы
    s.router.HandleFunc("/api/validators", s.handleGetValidators).Methods("GET")
    s.router.HandleFunc("/api/validator/{address}", s.handleGetValidator).Methods("GET")
    
    // Reown
    s.router.HandleFunc("/api/reown/session", s.handleCreateReownSession).Methods("POST")
    
    // Статистика
    s.router.HandleFunc("/api/stats", s.handleGetStats).Methods("GET")
    s.router.HandleFunc("/api/stats/fees", s.handleFeesStats).Methods("GET")
    
    // WebSocket
    s.router.HandleFunc("/ws", s.handleWebSocket)
}

// Start - запуск API сервера
func (s *APIServer) Start() {
    // CORS middleware
    handler := cors.New(cors.Options{
        AllowedOrigins:   []string{"*"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"*"},
        AllowCredentials: true,
    }).Handler(s.router)

    s.server = &http.Server{
        Addr:         ":" + s.port,
        Handler:      handler,
        ReadTimeout:  READ_TIMEOUT,
        WriteTimeout: WRITE_TIMEOUT,
        IdleTimeout:  IDLE_TIMEOUT,
    }

    log.Printf("🌐 API server started on port %s", s.port)
    if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatal("API server error:", err)
    }
}

// Stop - остановка API сервера
func (s *APIServer) Stop() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    if err := s.server.Shutdown(ctx); err != nil {
        log.Println("API server shutdown error:", err)
    }
}

// ======================================================
// HTTP HANDLERS
// ======================================================

func (s *APIServer) handleInfo(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    info := map[string]interface{}{
        "chain_id":        CHAIN_ID,
        "chain_id_hex":    CHAIN_ID_HEX,
        "chain_name":      CHAIN_NAME,
        "version":         VERSION,
        "owner":           YOUR_ADDRESS,
        "owner_btc":       YOUR_BTC_ADDRESS,
        "price":           FISHER_PRICE,
        "fee_percent":     FEE_PERCENT,
        "total_supply":    TOTAL_SUPPLY,
        "your_balance":    yourBalance,
        "your_fees":       yourFees,
        "block_height":    s.chain.GetHeight(),
        "block_time":      BLOCK_TIME.String(),
        "validators":      len(validators),
        "transactions":    len(transactions),
        "website":         WEBSITE_URL,
        "api":             API_URL,
        "rpc":             RPC_URL,
        "ws":              WS_URL,
        "explorer":        EXPLORER_URL,
        "github":          GITHUB_ORG,
        "repositories": map[string]string{
            "chain":     REPO_CHAIN,
            "node":      REPO_NODE,
            "wallet":    REPO_WALLET,
            "explorer":  REPO_EXPLORER,
            "bridge":    REPO_BRIDGE,
            "swap":      REPO_SWAP,
            "contracts": REPO_CONTRACTS,
            "sdk":       REPO_SDK,
            "docs":      REPO_DOCS,
        },
    }
    
    json.NewEncoder(w).Encode(info)
}

func (s *APIServer) handleGetBalance(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    address := vars["address"]
    
    balance := s.chain.GetBalance(address)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "address": address,
        "balance": balance,
    })
}

func (s *APIServer) handleGetAccount(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    address := vars["address"]
    
    accountsMutex.RLock()
    acc, exists := accounts[address]
    accountsMutex.RUnlock()
    
    w.Header().Set("Content-Type", "application/json")
    if !exists {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": "account not found"})
        return
    }
    
    json.NewEncoder(w).Encode(acc)
}

func (s *APIServer) handleSendTransaction(w http.ResponseWriter, r *http.Request) {
    var req struct {
        From    string  `json:"from"`
        To      string  `json:"to"`
        Amount  float64 `json:"amount"`
        Token   string  `json:"token"`
        Type    string  `json:"type"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    tx, err := CreateTransaction(req.From, req.To, req.Amount, req.Token, req.Type)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(tx)
}

func (s *APIServer) handleGetTransaction(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    hash := vars["hash"]
    
    txMutex.RLock()
    defer txMutex.RUnlock()
    
    for _, tx := range transactions {
        if hex.EncodeToString(tx.Hash) == hash {
            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(tx)
            return
        }
    }
    
    http.Error(w, "transaction not found", http.StatusNotFound)
}

func (s *APIServer) handleGetTransactions(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    txMutex.RLock()
    txs := make([]*Transaction, len(transactions))
    copy(txs, transactions)
    txMutex.RUnlock()
    
    json.NewEncoder(w).Encode(txs)
}

func (s *APIServer) handleGetBlock(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    heightStr := vars["height"]
    
    height, err := strconv.ParseUint(heightStr, 10, 64)
    if err != nil {
        http.Error(w, "invalid height", http.StatusBadRequest)
        return
    }
    
    // Поиск блока
    for _, block := range blocks {
        if block.Header.Height == height {
            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(block)
            return
        }
    }
    
    http.Error(w, "block not found", http.StatusNotFound)
}

func (s *APIServer) handleGetBlocks(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(blocks)
}

func (s *APIServer) handleGetLatestBlock(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    if len(blocks) > 0 {
        json.NewEncoder(w).Encode(blocks[len(blocks)-1])
    } else {
        json.NewEncoder(w).Encode(nil)
    }
}

func (s *APIServer) handleGetTokens(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    tokensList := make([]*Token, 0, len(tokens))
    for _, token := range tokens {
        tokensList = append(tokensList, token)
    }
    
    json.NewEncoder(w).Encode(tokensList)
}

func (s *APIServer) handleGetPrices(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    priceMutex.RLock()
    currentPrices := make(map[string]float64)
    for k, v := range prices {
        currentPrices[k] = v
    }
    priceMutex.RUnlock()
    
    json.NewEncoder(w).Encode(currentPrices)
}

func (s *APIServer) handleSwapQuote(w http.ResponseWriter, r *http.Request) {
    fromToken := r.URL.Query().Get("from")
    toToken := r.URL.Query().Get("to")
    amountStr := r.URL.Query().Get("amount")
    
    amount, err := strconv.ParseFloat(amountStr, 64)
    if err != nil {
        http.Error(w, "invalid amount", http.StatusBadRequest)
        return
    }
    
    route := findBestRoute(fromToken, toToken, amount)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(route)
}

func (s *APIServer) handleSwap(w http.ResponseWriter, r *http.Request) {
    var req struct {
        FromToken   string  `json:"from_token"`
        ToToken     string  `json:"to_token"`
        Amount      float64 `json:"amount"`
        User        string  `json:"user"`
        Aggregator  string  `json:"aggregator"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    route, err := Swap(req.FromToken, req.ToToken, req.Amount, req.User, req.Aggregator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(route)
}

func (s *APIServer) handleGetBridges(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    bridgeMutex.RLock()
    bridgesList := make([]*Bridge, 0, len(bridges))
    for _, b := range bridges {
        bridgesList = append(bridgesList, b)
    }
    bridgeMutex.RUnlock()
    
    json.NewEncoder(w).Encode(bridgesList)
}

func (s *APIServer) handleBridge(w http.ResponseWriter, r *http.Request) {
    var req struct {
        FromChain   int     `json:"from_chain"`
        ToChain     int     `json:"to_chain"`
        FromToken   string  `json:"from_token"`
        ToToken     string  `json:"to_token"`
        Amount      float64 `json:"amount"`
        User        string  `json:"user"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    bridgeTx, err := Bridge(req.FromChain, req.ToChain, req.FromToken, req.ToToken, req.Amount, req.User)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(bridgeTx)
}

func (s *APIServer) handleGetBridgeTx(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]
    
    bridgeMutex.RLock()
    tx, exists := bridgeTxs[id]
    bridgeMutex.RUnlock()
    
    if !exists {
        http.Error(w, "bridge tx not found", http.StatusNotFound)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(tx)
}

func (s *APIServer) handleAutoSell(w http.ResponseWriter, r *http.Request) {
    var req struct {
        User        string  `json:"user"`
        Amount      float64 `json:"amount"`
        TargetToken string  `json:"target_token"`
        TargetChain int     `json:"target_chain"`
        MinPrice    float64 `json:"min_price"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    request, err := AddAutoSellRequest(req.User, req.Amount, req.TargetToken, req.TargetChain, req.MinPrice)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(request)
}

func (s *APIServer) handleGetAutoSellRequests(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    autoSellMutex.RLock()
    requests := make([]*AutoSellResult, len(autoSellHistory))
    copy(requests, autoSellHistory)
    autoSellMutex.RUnlock()
    
    json.NewEncoder(w).Encode(requests)
}

func (s *APIServer) handleGetNFTs(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    nftMutex.RLock()
    nftsList := make([]*NFT, 0, len(nfts))
    for _, nft := range nfts {
        nftsList = append(nftsList, nft)
    }
    nftMutex.RUnlock()
    
    json.NewEncoder(w).Encode(nftsList)
}

func (s *APIServer) handleMintNFT(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Collection  string `json:"collection"`
        Name        string `json:"name"`
        Description string `json:"description"`
        Image       string `json:"image"`
        Creator     string `json:"creator"`
        Royalty     int    `json:"royalty"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    nft, err := MintNFT(req.Collection, req.Name, req.Description, req.Image, req.Creator, req.Royalty)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(nft)
}

func (s *APIServer) handleListNFT(w http.ResponseWriter, r *http.Request) {
    var req struct {
        NFTID   string  `json:"nft_id"`
        Seller  string  `json:"seller"`
        Price   float64 `json:"price"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    listing, err := ListNFT(req.NFTID, req.Seller, req.Price)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(listing)
}

func (s *APIServer) handleBuyNFT(w http.ResponseWriter, r *http.Request) {
    var req struct {
        ListingID string `json:"listing_id"`
        Buyer     string `json:"buyer"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    nft, err := BuyNFT(req.ListingID, req.Buyer)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(nft)
}

func (s *APIServer) handleStake(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Address   string  `json:"address"`
        Amount    float64 `json:"amount"`
        Validator string  `json:"validator"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    stake, err := Stake(req.Address, req.Amount, req.Validator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stake)
}

func (s *APIServer) handleGetStake(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    address := vars["address"]
    
    stakeMutex.RLock()
    userStakes := make([]*Stake, 0)
    for _, stake := range stakes {
        if stake.Address == address {
            userStakes = append(userStakes, stake)
        }
    }
    stakeMutex.RUnlock()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(userStakes)
}

func (s *APIServer) handleClaimRewards(w http.ResponseWriter, r *http.Request) {
    var req struct {
        StakeID string `json:"stake_id"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    reward, err := ClaimRewards(req.StakeID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]float64{"reward": reward})
}

func (s *APIServer) handleGetLaunchpads(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    launchMutex.RLock()
    launchpadsList := make([]*Launchpad, 0, len(launchpads))
    for _, lp := range launchpads {
        launchpadsList = append(launchpadsList, lp)
    }
    launchMutex.RUnlock()
    
    json.NewEncoder(w).Encode(launchpadsList)
}

func (s *APIServer) handleCreateLaunchpad(w http.ResponseWriter, r *http.Request) {
    var req struct {
        TokenName   string  `json:"token_name"`
        TokenSymbol string  `json:"token_symbol"`
        Price       float64 `json:"price"`
        TotalSupply float64 `json:"total_supply"`
        SaleAmount  float64 `json:"sale_amount"`
        StartTime   int64   `json:"start_time"`
        EndTime     int64   `json:"end_time"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    launchpad, err := CreateLaunchpad(req.TokenName, req.TokenSymbol, req.Price, req.TotalSupply, req.SaleAmount, req.StartTime, req.EndTime)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(launchpad)
}

func (s *APIServer) handleBuyLaunchpad(w http.ResponseWriter, r *http.Request) {
    var req struct {
        LaunchpadID string  `json:"launchpad_id"`
        User        string  `json:"user"`
        Amount      float64 `json:"amount"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    err := BuyLaunchpad(req.LaunchpadID, req.User, req.Amount)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (s *APIServer) handleGetValidators(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    valMutex.RLock()
    validatorsList := make([]*Validator, 0, len(validators))
    for _, v := range validators {
        validatorsList = append(validatorsList, v)
    }
    valMutex.RUnlock()
    
    json.NewEncoder(w).Encode(validatorsList)
}

func (s *APIServer) handleGetValidator(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    address := vars["address"]
    
    valMutex.RLock()
    val, exists := validators[address]
    valMutex.RUnlock()
    
    if !exists {
        http.Error(w, "validator not found", http.StatusNotFound)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(val)
}

func (s *APIServer) handleCreateReownSession(w http.ResponseWriter, r *http.Request) {
    var req struct {
        PeerMeta map[string]interface{} `json:"peer_meta"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    session := CreateReownSession(req.PeerMeta)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(session)
}

func (s *APIServer) handleGetStats(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    stats := map[string]interface{}{
        "total_blocks":      len(blocks),
        "total_transactions": len(transactions),
        "total_accounts":    len(accounts),
        "total_validators":  len(validators),
        "total_fees":        yourFees,
        "your_balance":      yourBalance,
        "active_users":      len(accounts),
        "total_supply":      TOTAL_SUPPLY,
        "circulating_supply": yourBalance,
        "avg_block_time":    BLOCK_TIME.String(),
        "chain_id":          CHAIN_ID,
        "version":           VERSION,
    }
    
    json.NewEncoder(w).Encode(stats)
}

func (s *APIServer) handleFeesStats(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    json.NewEncoder(w).Encode(map[string]float64{
        "total_fees":    yourFees,
        "your_balance":  yourBalance,
        "fee_percent":   FEE_PERCENT,
    })
}

// ======================================================
// WEBSOCKET HANDLER
// ======================================================

func (s *APIServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("WebSocket upgrade error:", err)
        return
    }
    
    s.mu.Lock()
    s.clients[conn] = true
    s.mu.Unlock()
    
    go func() {
        defer func() {
            s.mu.Lock()
            delete(s.clients, conn)
            s.mu.Unlock()
            conn.Close()
        }()
        
        for {
            _, _, err := conn.ReadMessage()
            if err != nil {
                break
            }
        }
    }()
}

// broadcastAutoSellResult - рассылка результата авто продажи
func broadcastAutoSellResult(result *AutoSellResult) {
    data, err := json.Marshal(map[string]interface{}{
        "type":   "autosell",
        "result": result,
    })
    if err != nil {
        return
    }
    
    select {
    case broadcast <- data:
    default:
    }
}

// broadcastBlock - рассылка блока
func broadcastBlock(block *Block) {
    data, err := json.Marshal(map[string]interface{}{
        "type":  "block",
        "block": block,
    })
    if err != nil {
        return
    }
    
    select {
    case broadcast <- data:
    default:
    }
}

// ======================================================
// P2P СЕРВЕР
// ======================================================

// P2PServer - структура P2P сервера
type P2PServer struct {
    host    host.Host
    chain   *Blockchain
    port    string
    peers   map[peer.ID]*P2PPeer
    mu      sync.RWMutex
    running bool
}

// NewP2PServer - создание P2P сервера
func NewP2PServer(chain *Blockchain, port string) (*P2PServer, error) {
    // Создание мультиадреса
    sourceMultiAddr, _ := multiaddr.NewMultiaddr(fmt.Sprintf("/ip4/0.0.0.0/tcp/%s", port))
    
    // Создание хоста
    h, err := libp2p.New(
        libp2p.ListenAddrs(sourceMultiAddr),
        libp2p.EnableAutoRelay(),
    )
    if err != nil {
        return nil, err
    }
    
    return &P2PServer{
        host:    h,
        chain:   chain,
        port:    port,
        peers:   make(map[peer.ID]*P2PPeer),
        running: false,
    }, nil
}

// Start - запуск P2P сервера
func (s *P2PServer) Start() {
    s.running = true
    
    log.Printf("📡 P2P server started on port %s", s.port)
    log.Printf("   Peer ID: %s", s.host.ID().Pretty())
    
    // Запуск обнаружения пиров
    go s.discoverPeers()
}

// Stop - остановка P2P сервера
func (s *P2PServer) Stop() {
    s.running = false
    s.host.Close()
}

// discoverPeers - обнаружение пиров
func (s *P2PServer) discoverPeers() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for s.running {
        <-ticker.C
        // Здесь логика обнаружения пиров
    }
}

// ======================================================
// ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ
// ======================================================

// generateID - генерация ID
func generateID(prefix string) string {
    data := make([]byte, 16)
    rand.Read(data)
    return prefix + "_" + hex.EncodeToString(data)
}

// generateTopic - генерация топика
func generateTopic() string {
    data := make([]byte, 32)
    rand.Read(data)
    return hex.EncodeToString(data)
}

// generateTxHash - генерация хеша транзакции
func generateTxHash() string {
    data := make([]byte, 32)
    rand.Read(data)
    return "0x" + hex.EncodeToString(data)
}

// generateContractAddress - генерация адреса контракта
func generateContractAddress() string {
    data := make([]byte, 20)
    rand.Read(data)
    return "0x" + hex.EncodeToString(data)
}

// calculateHash - вычисление хеша
func calculateHash(data []byte) []byte {
    hash := sha256.Sum256(data)
    return hash[:]
}

// calculateBlockHash - вычисление хеша блока
func calculateBlockHash(block *Block) []byte {
    data := bytes.Join([][]byte{
        block.Header.PrevBlockHash,
        block.Header.MerkleRoot,
        []byte(strconv.FormatInt(block.Header.Timestamp, 10)),
        []byte(strconv.FormatUint(block.Header.Height, 10)),
        []byte(block.Header.Proposer),
        []byte(strconv.FormatUint(block.Header.Nonce, 10)),
    }, []byte{})
    return calculateHash(data)
}

// calculateMerkleRoot - вычисление меркл рута
func calculateMerkleRoot(txs []*Transaction) []byte {
    if len(txs) == 0 {
        return make([]byte, 32)
    }
    
    var hashes [][]byte
    for _, tx := range txs {
        hashes = append(hashes, tx.Hash)
    }
    
    for len(hashes) > 1 {
        var newHashes [][]byte
        for i := 0; i < len(hashes); i += 2 {
            if i+1 < len(hashes) {
                hash := calculateHash(bytes.Join([][]byte{hashes[i], hashes[i+1]}, []byte{}))
                newHashes = append(newHashes, hash)
            } else {
                newHashes = append(newHashes, hashes[i])
            }
        }
        hashes = newHashes
    }
    
    return hashes[0]
}

// getCurrentPrice - получение текущей цены
func getCurrentPrice(token string, chainID int) float64 {
    priceMutex.RLock()
    defer priceMutex.RUnlock()
    
    if price, ok := prices[token]; ok {
        return price
    }
    return FISHER_PRICE
}

// ======================================================
// ИНИЦИАЛИЗАЦИЯ
// ======================================================

// initTokens - инициализация токенов
func initTokens() {
    tokens["FISHER"] = &Token{
        Symbol:      "FISHER",
        Name:        "Fisher Protocol",
        Address:     FISHER_CONTRACT,
        ChainID:     CHAIN_ID,
        Decimals:    18,
        TotalSupply: TOTAL_SUPPLY,
        Price:       FISHER_PRICE,
        PriceUSD:    FISHER_PRICE,
        Liquidity:   TOTAL_SUPPLY,
        Logo:        WEBSITE_URL + "/fisher.png",
    }
    
    tokens["ETH"] = &Token{
        Symbol:   "ETH",
        Name:     "Ethereum",
        Address:  "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE",
        ChainID:  1,
        Decimals: 18,
        Price:    3500,
        PriceUSD: 3500,
        Logo:     WEBSITE_URL + "/eth.png",
    }
    
    tokens["BTC"] = &Token{
        Symbol:   "BTC",
        Name:     "Bitcoin",
        Address:  "0xbBbBBBBbbBBBbbbBbbBbbbbBBbBbbbbBbBbbBBbB",
        ChainID:  1,
        Decimals: 8,
        Price:    60000,
        PriceUSD: 60000,
        Logo:     WEBSITE_URL + "/btc.png",
    }
    
    tokens["USDT"] = &Token{
        Symbol:   "USDT",
        Name:     "Tether USD",
        Address:  "0xdAC17F958D2ee523a2206206994597C13D831ec7",
        ChainID:  1,
        Decimals: 6,
        Price:    1,
        PriceUSD: 1,
        Logo:     WEBSITE_URL + "/usdt.png",
    }
    
    tokens["USDC"] = &Token{
        Symbol:   "USDC",
        Name:     "USD Coin",
        Address:  "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
        ChainID:  1,
        Decimals: 6,
        Price:    1,
        PriceUSD: 1,
        Logo:     WEBSITE_URL + "/usdc.png",
    }
    
    tokens["BNB"] = &Token{
        Symbol:   "BNB",
        Name:     "BNB",
        Address:  "0xB8c77482e45F1F44dE1745F52C74426C631bDD52",
        ChainID:  56,
        Decimals: 18,
        Price:    600,
        PriceUSD: 600,
        Logo:     WEBSITE_URL + "/bnb.png",
    }
    
    log.Printf("✅ Loaded %d tokens", len(tokens))
}

// initPools - инициализация пулов
func initPools() {
    poolID := 1
    
    // Пул FISHER/USDT
    pools[fmt.Sprintf("pool-%d", poolID)] = &Pool{
        ID:        fmt.Sprintf("pool-%d", poolID),
        ChainID:   CHAIN_ID,
        TokenA:    "FISHER",
        TokenB:    "USDT",
        ReserveA:  1_000_000_000,
        ReserveB:  1_000_000_000 * FISHER_PRICE,
        Price:     FISHER_PRICE,
        Liquidity: 1_000_000_000 * FISHER_PRICE * 2,
        Fee:       3,
        YourFee:   FEE_PERCENT,
        Volume24h: 100_000_000,
        APR:       12.5,
        CreatedAt: time.Now().Unix(),
    }
    poolID++
    
    // Пул FISHER/ETH
    pools[fmt.Sprintf("pool-%d", poolID)] = &Pool{
        ID:        fmt.Sprintf("pool-%d", poolID),
        ChainID:   CHAIN_ID,
        TokenA:    "FISHER",
        TokenB:    "ETH",
        ReserveA:  500_000_000,
        ReserveB:  500_000_000 * FISHER_PRICE / 3500,
        Price:     FISHER_PRICE / 3500,
        Liquidity: 500_000_000 * FISHER_PRICE * 2,
        Fee:       3,
        YourFee:   FEE_PERCENT,
        Volume24h: 50_000_000,
        APR:       15.0,
        CreatedAt: time.Now().Unix(),
    }
    poolID++
    
    // Пул FISHER/BTC
    pools[fmt.Sprintf("pool-%d", poolID)] = &Pool{
        ID:        fmt.Sprintf("pool-%d", poolID),
        ChainID:   CHAIN_ID,
        TokenA:    "FISHER",
        TokenB:    "BTC",
        ReserveA:  200_000_000,
        ReserveB:  200_000_000 * FISHER_PRICE / 60000,
        Price:     FISHER_PRICE / 60000,
        Liquidity: 200_000_000 * FISHER_PRICE * 2,
        Fee:       3,
        YourFee:   FEE_PERCENT,
        Volume24h: 20_000_000,
        APR:       10.0,
        CreatedAt: time.Now().Unix(),
    }
    
    log.Printf("✅ Loaded %d pools", len(pools))
}

// initBridges - инициализация мостов
func initBridges() {
    bridgeID := 1
    
    // Мост Fisher ↔ Ethereum
    bridges[fmt.Sprintf("bridge-%d", bridgeID)] = &Bridge{
        ID:        fmt.Sprintf("bridge-%d", bridgeID),
        FromChain: CHAIN_ID,
        ToChain:   1,
        FromToken: "FISHER",
        ToToken:   "FISHER",
        Fee:       1,
        YourFee:   FEE_PERCENT,
        IsActive:  true,
        MinAmount: 10,
        MaxAmount: 1_000_000,
    }
    bridgeID++
    
    // Мост Fisher ↔ BSC
    bridges[fmt.Sprintf("bridge-%d", bridgeID)] = &Bridge{
        ID:        fmt.Sprintf("bridge-%d", bridgeID),
        FromChain: CHAIN_ID,
        ToChain:   56,
        FromToken: "FISHER",
        ToToken:   "FISHER",
        Fee:       1,
        YourFee:   FEE_PERCENT,
        IsActive:  true,
        MinAmount: 10,
        MaxAmount: 1_000_000,
    }
    bridgeID++
    
    // Мост Fisher ↔ Polygon
    bridges[fmt.Sprintf("bridge-%d", bridgeID)] = &Bridge{
        ID:        fmt.Sprintf("bridge-%d", bridgeID),
        FromChain: CHAIN_ID,
        ToChain:   137,
        FromToken: "FISHER",
        ToToken:   "FISHER",
        Fee:       1,
        YourFee:   FEE_PERCENT,
        IsActive:  true,
        MinAmount: 10,
        MaxAmount: 1_000_000,
    }
    
    log.Printf("✅ Loaded %d bridges", len(bridges))
}

// initValidators - инициализация валидаторов
func initValidators() {
    validators[YOUR_ADDRESS] = &Validator{
        Address:    YOUR_ADDRESS,
        PubKey:     []byte("fisher_validator_1"),
        Power:      1000,
        Commission: 5.0,
        Stake:      INITIAL_SUPPLY * 0.1,
        Delegators: 0,
        Blocks:     0,
        IsActive:   true,
        LastBlock:  time.Now().Unix(),
    }
    
    validatorSet = append(validatorSet, YOUR_ADDRESS)
    
    log.Printf("✅ Loaded %d validators", len(validators))
}

// initPrices - инициализация цен
func initPrices() {
    priceMutex.Lock()
    defer priceMutex.Unlock()
    
    prices["FISHER"] = FISHER_PRICE
    prices["ETH"] = 3500
    prices["BTC"] = 60000
    prices["USDT"] = 1
    prices["USDC"] = 1
    prices["BNB"] = 600
    
    log.Printf("✅ Loaded %d prices", len(prices))
}

// ======================================================
// ОСНОВНАЯ ФУНКЦИЯ
// ======================================================

func main() {
    // Парсинг флагов
    configPath := flag.String("config", "config.json", "path to config file")
    genesisPath := flag.String("genesis", "genesis.json", "path to genesis file")
    flag.Parse()

    // Загрузка конфигурации
    var cfg Config
    data, err := os.ReadFile(*configPath)
    if err == nil {
        json.Unmarshal(data, &cfg)
    }

    log.Println("╔══════════════════════════════════════════════════════════════╗")
    log.Println("║     🔥 FISHER PROTOCOL - ULTIMATE BLOCKCHAIN 🔥            ║")
    log.Println("╠══════════════════════════════════════════════════════════════╣")
    log.Printf("║  Chain ID: %d (0x%s)", CHAIN_ID, CHAIN_ID_HEX)
    log.Printf("║  Chain Name: %s", CHAIN_NAME)
    log.Printf("║  Version: %s", VERSION)
    log.Printf("║  Owner: %s", YOUR_ADDRESS)
    log.Printf("║  Owner BTC: %s", YOUR_BTC_ADDRESS)
    log.Printf("║  Total Supply: 666,000,000,000,000 FISHER")
    log.Printf("║  Your Balance: 666,000,000,000,000 FISHER")
    log.Printf("║  Price: $%.0f", FISHER_PRICE)
    log.Printf("║  Fee: %d%% → YOU", FEE_PERCENT)
    log.Printf("║  Website: %s", WEBSITE_URL)
    log.Printf("║  GitHub: %s", GITHUB_ORG)
    log.Println("╠══════════════════════════════════════════════════════════════╣")
    log.Printf("║  Components:                                               ║")
    log.Printf("║    • Blockchain Core                                       ║")
    log.Printf("║    • Swap DEX                                              ║")
    log.Printf("║    • Bridge                                                 ║")
    log.Printf("║    • Auto-Sell Engine                                      ║")
    log.Printf("║    • NFT Marketplace                                       ║")
    log.Printf("║    • Staking                                               ║")
    log.Printf("║    • Launchpad                                             ║")
    log.Printf("║    • DAO                                                   ║")
    log.Printf("║    • Oracle                                                ║")
    log.Printf("║    • Aggregators                                           ║")
    log.Printf("║    • Reown (WalletConnect)                                 ║")
    log.Println("╚══════════════════════════════════════════════════════════════╝")

    // Создание контекста
    ctx, cancel = context.WithCancel(context.Background())
    defer cancel()

    // Инициализация базы данных
    opts := badger.DefaultOptions(DB_PATH).
        WithMemTableSize(DB_CACHE_SIZE << 20).
        WithMaxLevels(7).
        WithMaxTableSize(64 << 20).
        WithNumCompactors(4)
    
    db, err = badger.Open(opts)
    if err != nil {
        log.Fatal("Failed to open database:", err)
    }
    defer db.Close()

    // Инициализация блокчейна
    blockchain, err = NewBlockchain(&cfg, *genesisPath)
    if err != nil {
        log.Fatal("Failed to init blockchain:", err)
    }

    // Инициализация компонентов
    initTokens()
    initPools()
    initBridges()
    initAggregators()
    initValidators()
    initPrices()

    // Запуск P2P сервера
    p2p, err := NewP2PServer(blockchain, P2P_PORT)
    if err != nil {
        log.Fatal("Failed to init P2P:", err)
    }
    go p2p.Start()

    // Запуск API сервера
    api := NewAPIServer(blockchain, API_PORT)
    go api.Start()

    // Запуск обработчика автопродажи
    go processAutoSellQueue()

    // Запуск WebSocket broadcaster
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            case msg := <-broadcast:
                api.mu.RLock()
                for client := range api.clients {
                    err := client.WriteMessage(websocket.TextMessage, msg)
                    if err != nil {
                        client.Close()
                        delete(api.clients, client)
                    }
                }
                api.mu.RUnlock()
            }
        }
    }()

    log.Printf("✅ Blockchain started at height %d", blockchain.GetHeight())
    log.Printf("🔗 Tip: %x", blockchain.GetTip())
    log.Printf("💰 Your balance: %.0f FISHER", blockchain.GetBalance(YOUR_ADDRESS))
    log.Printf("🌐 API: http://localhost:%s", API_PORT)
    log.Printf("📡 P2P Peer ID: %s", p2p.host.ID().Pretty())

    // Ожидание сигнала завершения
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan

    log.Println("🛑 Shutting down...")
    cancel()
    
    // Graceful shutdown
    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer shutdownCancel()
    
    p2p.Stop()
    api.Stop()
    
    log.Println("✅ Blockchain stopped")
}
