package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "math/rand"
    "net"
    "net/http"
    "os"
    "sync"
    "time"
    "strings"
    "strconv"

    "github.com/gorilla/mux"
    "github.com/gorilla/handlers"
    "github.com/gorilla/websocket"
    "github.com/joho/godotenv"
)

// ======================================================
// FISHER PROTOCOL - ПОЛНОЕ ОБЪЕДИНЕНИЕ
// Chain ID: FISHER
// Chain Name: Fisher Protocol
// Нативная монета: FISHER (без контрактов)
// Сайт: https://fisherprotocol.vercel.app
// Версия: 15.0.0 (ФИНАЛЬНАЯ)
// ======================================================

const (
    // ========== ОСНОВНЫЕ ПАРАМЕТРЫ ==========
    CHAIN_ID          = "FISHER"
    CHAIN_NAME        = "Fisher Protocol"
    CHAIN_ID_HEX      = "0x" + "666"
    BLOCK_TIME        = 6 * time.Second
    NATIVE_CURRENCY   = "FISHER"
    NATIVE_DECIMALS   = 18
    
    // ========== ВАШ САЙТ ==========
    SITE_URL          = "https://fisherprotocol.vercel.app"
    RPC_URL           = SITE_URL + "/api/rpc"
    WSS_URL           = "wss://fisherprotocol.vercel.app/api/ws"
    EXPLORER_URL      = SITE_URL + "/explorer"
    API_URL           = SITE_URL + "/api"
    
    // ========== ВАШИ АДРЕСА ==========
    YOUR_ADDRESS      = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    YOUR_BTC_ADDRESS  = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
    
    // ========== ПАРАМЕТРЫ FISHER ==========
    INITIAL_SUPPLY    = 10_000_000
    FISHER_PRICE      = 666.0
    FEE_PERCENT       = 10
    
    // ========== ПАРАМЕТРЫ БИРЖ ==========
    EXCHANGE_FEE      = 0.1
    OUR_EXCHANGE_FEE  = FEE_PERCENT
    
    // ========== ВЕРСИЯ ==========
    VERSION           = "15.0.0"
)

// ======================================================
// ГЛОБАЛЬНЫЕ ПЕРЕМЕННЫЕ
// ======================================================

var (
    // ВАШ БАЛАНС
    YourBalance        float64 = INITIAL_SUPPLY
    YourMinedCoins      = make(map[string]float64)
    YourExchangeFees    = make(map[string]float64)
    YourTradingFees     = make(map[string]float64)
    
    // Общее предложение
    TotalSupply        float64 = INITIAL_SUPPLY
    
    // Пользователи
    Users              = make(map[string]*User)
    FreeMintClaimed    = make(map[string]bool)
    
    // ========== ВСЕ БИРЖИ МИРА ==========
    Exchanges          = make(map[string]*Exchange)
    ExchangePairs      = make(map[string][]*TradingPair)
    ExchangePrices     = make(map[string]map[string]float64)
    ExchangeBalances   = make(map[string]map[string]float64)
    
    // ========== АГРЕГАТОРЫ ==========
    SwapAggregators    = make(map[string]*SwapAggregator)
    BridgeAggregators  = make(map[string]*BridgeAggregator)
    FisherAggregator   *FisherAggregator
    
    // ========== ПУЛЫ И МОСТЫ ==========
    Pools              = make(map[string]*Pool)
    Bridges            = make(map[string]*Bridge)
    
    // ========== NFT ==========
    NFTs               = make(map[string]*NFT)
    
    // ========== СТЕЙКИНГ ==========
    Stakes             = make(map[string]*StakePosition)
    
    // ========== БЛОКИ ==========
    Blocks             = make([]*Block, 0)
    Mempool            = make([]Transaction, 0)
    
    // ========== СТАТИСТИКА ==========
    TotalBlocks        int64   = 0
    TotalFees          float64 = 0
    TotalFeesToYou     float64 = 0
    TotalSwaps         int64   = 0
    TotalBridges       int64   = 0
    TotalMints         int64   = 0
    TotalTrades        int64   = 0
    
    // ========== WEBSOCKET ==========
    wsClients = make(map[*websocket.Conn]bool)
    wsMutex   = sync.Mutex{}
)

// ======================================================
// СТРУКТУРЫ ДАННЫХ
// ======================================================

// User - пользователь
type User struct {
    Address         string             `json:"address"`
    Balance         float64            `json:"balance"`
    Staked          float64            `json:"staked"`
    StakingReward   float64            `json:"staking_reward"`
    FreeMintClaimed bool               `json:"free_mint_claimed"`
    Referrer        string             `json:"referrer"`
    ReferralCount   int                `json:"referral_count"`
    ReferralEarned  float64            `json:"referral_earned"`
    NFTs            []string           `json:"nfts"`
    CreatedAt       time.Time          `json:"created_at"`
    LastActive      time.Time          `json:"last_active"`
    TotalMined      float64            `json:"total_mined"`
    TotalSwapped    float64            `json:"total_swapped"`
    TotalBridged    float64            `json:"total_bridged"`
    Balances        map[string]float64 `json:"balances"`
    ExchangeFees    map[string]float64 `json:"exchange_fees"`
    AggregatorFees  map[string]float64 `json:"aggregator_fees"`
    Nonce           uint64             `json:"nonce"`
}

// Exchange - биржа
type Exchange struct {
    ID              string    `json:"id"`
    Name            string    `json:"name"`
    Type            string    `json:"type"`
    URL             string    `json:"url"`
    APIEndpoint     string    `json:"api_endpoint"`
    Fee             float64   `json:"fee"`
    OurFee          float64   `json:"our_fee"`
    MakerFee        float64   `json:"maker_fee"`
    TakerFee        float64   `json:"taker_fee"`
    SupportedTokens []string  `json:"supported_tokens"`
    TradingPairs    []string  `json:"trading_pairs"`
    Volume24h       float64   `json:"volume_24h"`
    ActiveUsers     int64     `json:"active_users"`
    IsActive        bool      `json:"is_active"`
    Country         string    `json:"country"`
    FoundedYear     int       `json:"founded_year"`
    OurEarnings     float64   `json:"our_earnings"`
    FisherListed    bool      `json:"fisher_listed"`
    FisherPair      string    `json:"fisher_pair"`
}

// TradingPair - торговая пара
type TradingPair struct {
    ID          string  `json:"id"`
    BaseToken   string  `json:"base_token"`
    QuoteToken  string  `json:"quote_token"`
    Price       float64 `json:"price"`
    Change24h   float64 `json:"change_24h"`
    Volume24h   float64 `json:"volume_24h"`
    FisherPrice float64 `json:"fisher_price"`
}

// Trade - сделка
type Trade struct {
    ID          string    `json:"id"`
    Exchange    string    `json:"exchange"`
    Pair        string    `json:"pair"`
    Side        string    `json:"side"`
    Price       float64   `json:"price"`
    Amount      float64   `json:"amount"`
    Total       float64   `json:"total"`
    Fee         float64   `json:"fee"`
    OurFee      float64   `json:"our_fee"`
    Timestamp   time.Time `json:"timestamp"`
}

// SwapAggregator - агрегатор свапов
type SwapAggregator struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Fee         float64  `json:"fee"`
    OurFee      float64  `json:"our_fee"`
    TotalVolume float64  `json:"total_volume"`
    TotalSwaps  int64    `json:"total_swaps"`
    OurEarnings float64  `json:"our_earnings"`
    IsActive    bool     `json:"is_active"`
}

// BridgeAggregator - агрегатор мостов
type BridgeAggregator struct {
    ID           string   `json:"id"`
    Name         string   `json:"name"`
    Fee          float64  `json:"fee"`
    OurFee       float64  `json:"our_fee"`
    TotalVolume  float64  `json:"total_volume"`
    TotalBridges int64    `json:"total_bridges"`
    OurEarnings  float64  `json:"our_earnings"`
    IsActive     bool     `json:"is_active"`
}

// FisherAggregator - собственный агрегатор
type FisherAggregator struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Fee         float64  `json:"fee"`
    OurFee      float64  `json:"our_fee"`
    TotalVolume float64  `json:"total_volume"`
    TotalSwaps  int64    `json:"total_swaps"`
    OurEarnings float64  `json:"our_earnings"`
    IsActive    bool     `json:"is_active"`
}

// Pool - пул ликвидности
type Pool struct {
    ID        string  `json:"id"`
    TokenA    string  `json:"token_a"`
    TokenB    string  `json:"token_b"`
    ReserveA  float64 `json:"reserve_a"`
    ReserveB  float64 `json:"reserve_b"`
    Fee       float64 `json:"fee"`
    TVL       float64 `json:"tvl"`
    Volume24h float64 `json:"volume_24h"`
    APR       float64 `json:"apr"`
}

// Bridge - мост
type Bridge struct {
    ID        string `json:"id"`
    FromChain string `json:"from_chain"`
    ToChain   string `json:"to_chain"`
    Fee       int    `json:"fee"`
    IsActive  bool   `json:"is_active"`
}

// NFT - невзаимозаменяемый токен
type NFT struct {
    ID          string      `json:"id"`
    Name        string      `json:"name"`
    Description string      `json:"description"`
    Image       string      `json:"image"`
    Owner       string      `json:"owner"`
    Creator     string      `json:"creator"`
    Price       float64     `json:"price"`
    ForSale     bool        `json:"for_sale"`
    Attributes  []Attribute `json:"attributes"`
}

// Attribute - атрибут NFT
type Attribute struct {
    TraitType string `json:"trait_type"`
    Value     string `json:"value"`
}

// StakePosition - позиция стейкинга
type StakePosition struct {
    ID          string    `json:"id"`
    Owner       string    `json:"owner"`
    Amount      float64   `json:"amount"`
    StartTime   time.Time `json:"start_time"`
    LastClaim   time.Time `json:"last_claim"`
    Reward      float64   `json:"reward"`
}

// Block - блок
type Block struct {
    Height      int64         `json:"height"`
    Hash        string        `json:"hash"`
    PrevHash    string        `json:"prev_hash"`
    Timestamp   time.Time     `json:"timestamp"`
    Proposer    string        `json:"proposer"`
    Reward      float64       `json:"reward"`
    Fee         float64       `json:"fee"`
    Txs         []Transaction `json:"transactions"`
}

// Transaction - транзакция
type Transaction struct {
    Hash      string    `json:"hash"`
    From      string    `json:"from"`
    To        string    `json:"to"`
    Amount    float64   `json:"amount"`
    Fee       float64   `json:"fee"`
    Type      string    `json:"type"`
    Status    string    `json:"status"`
    Timestamp time.Time `json:"timestamp"`
    Block     int64     `json:"block"`
}

// ======================================================
// ИНИЦИАЛИЗАЦИЯ
// ======================================================

func initAll() {
    initExchanges()
    initAggregators()
    initPools()
    initBridges()
    initNFTs()
    initTestUsers()
}

func initExchanges() {
    // Binance
    Exchanges["binance"] = &Exchange{
        ID:           "binance",
        Name:         "Binance",
        Type:         "cex",
        URL:          "https://www.binance.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "BNB", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       76_000_000_000,
        ActiveUsers:     150_000_000,
        IsActive:        true,
        Country:         "Cayman Islands",
        FoundedYear:     2017,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Coinbase
    Exchanges["coinbase"] = &Exchange{
        ID:           "coinbase",
        Name:         "Coinbase",
        Type:         "cex",
        URL:          "https://www.coinbase.com",
        Fee:          0.5,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.4,
        TakerFee:     0.6,
        SupportedTokens: []string{"BTC", "ETH", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USD", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       3_100_000_000,
        ActiveUsers:     98_000_000,
        IsActive:        true,
        Country:         "USA",
        FoundedYear:     2012,
        FisherListed:    true,
        FisherPair:      "FISHER/USD",
    }
    
    // Kraken
    Exchanges["kraken"] = &Exchange{
        ID:           "kraken",
        Name:         "Kraken",
        Type:         "cex",
        URL:          "https://www.kraken.com",
        Fee:          0.26,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.16,
        TakerFee:     0.26,
        SupportedTokens: []string{"BTC", "ETH", "ADA", "DOT", "FISHER"},
        TradingPairs:    []string{"FISHER/USD", "FISHER/EUR", "FISHER/BTC"},
        Volume24h:       1_500_000_000,
        ActiveUsers:     9_000_000,
        IsActive:        true,
        Country:         "USA",
        FoundedYear:     2011,
        FisherListed:    true,
        FisherPair:      "FISHER/USD",
    }
    
    // KuCoin
    Exchanges["kucoin"] = &Exchange{
        ID:           "kucoin",
        Name:         "KuCoin",
        Type:         "cex",
        URL:          "https://www.kucoin.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "KCS", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       2_200_000_000,
        ActiveUsers:     27_000_000,
        IsActive:        true,
        Country:         "Seychelles",
        FoundedYear:     2017,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Bybit
    Exchanges["bybit"] = &Exchange{
        ID:           "bybit",
        Name:         "Bybit",
        Type:         "cex",
        URL:          "https://www.bybit.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "SOL", "ADA", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       5_600_000_000,
        ActiveUsers:     15_000_000,
        IsActive:        true,
        Country:         "Dubai",
        FoundedYear:     2018,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // OKX
    Exchanges["okx"] = &Exchange{
        ID:           "okx",
        Name:         "OKX",
        Type:         "cex",
        URL:          "https://www.okx.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.08,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "OKB", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       4_800_000_000,
        ActiveUsers:     20_000_000,
        IsActive:        true,
        Country:         "Seychelles",
        FoundedYear:     2017,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Gate.io
    Exchanges["gateio"] = &Exchange{
        ID:           "gateio",
        Name:         "Gate.io",
        Type:         "cex",
        URL:          "https://www.gate.io",
        Fee:          0.2,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.2,
        TakerFee:     0.2,
        SupportedTokens: []string{"BTC", "ETH", "GT", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       1_800_000_000,
        ActiveUsers:     10_000_000,
        IsActive:        true,
        Country:         "Cayman Islands",
        FoundedYear:     2013,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // MEXC
    Exchanges["mexc"] = &Exchange{
        ID:           "mexc",
        Name:         "MEXC Global",
        Type:         "cex",
        URL:          "https://www.mexc.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "MX", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       2_500_000_000,
        ActiveUsers:     8_000_000,
        IsActive:        true,
        Country:         "Seychelles",
        FoundedYear:     2018,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Huobi
    Exchanges["huobi"] = &Exchange{
        ID:           "huobi",
        Name:         "Huobi Global",
        Type:         "cex",
        URL:          "https://www.huobi.com",
        Fee:          0.2,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.2,
        TakerFee:     0.2,
        SupportedTokens: []string{"BTC", "ETH", "HT", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       2_100_000_000,
        ActiveUsers:     15_000_000,
        IsActive:        true,
        Country:         "Seychelles",
        FoundedYear:     2013,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Bitget
    Exchanges["bitget"] = &Exchange{
        ID:           "bitget",
        Name:         "Bitget",
        Type:         "cex",
        URL:          "https://www.bitget.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.1,
        SupportedTokens: []string{"BTC", "ETH", "BGB", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       3_200_000_000,
        ActiveUsers:     8_000_000,
        IsActive:        true,
        Country:         "Singapore",
        FoundedYear:     2018,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Bitfinex
    Exchanges["bitfinex"] = &Exchange{
        ID:           "bitfinex",
        Name:         "Bitfinex",
        Type:         "cex",
        URL:          "https://www.bitfinex.com",
        Fee:          0.2,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.1,
        TakerFee:     0.2,
        SupportedTokens: []string{"BTC", "ETH", "LEO", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USD", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       1_200_000_000,
        ActiveUsers:     3_000_000,
        IsActive:        true,
        Country:         "British Virgin Islands",
        FoundedYear:     2012,
        FisherListed:    true,
        FisherPair:      "FISHER/USD",
    }
    
    // Crypto.com
    Exchanges["cryptocom"] = &Exchange{
        ID:           "cryptocom",
        Name:         "Crypto.com",
        Type:         "cex",
        URL:          "https://crypto.com",
        Fee:          0.1,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.075,
        TakerFee:     0.075,
        SupportedTokens: []string{"BTC", "ETH", "CRO", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USDT", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       2_800_000_000,
        ActiveUsers:     10_000_000,
        IsActive:        true,
        Country:         "Singapore",
        FoundedYear:     2016,
        FisherListed:    true,
        FisherPair:      "FISHER/USDT",
    }
    
    // Gemini
    Exchanges["gemini"] = &Exchange{
        ID:           "gemini",
        Name:         "Gemini",
        Type:         "cex",
        URL:          "https://www.gemini.com",
        Fee:          0.35,
        OurFee:       FEE_PERCENT,
        MakerFee:     0.2,
        TakerFee:     0.35,
        SupportedTokens: []string{"BTC", "ETH", "GUSD", "SOL", "FISHER"},
        TradingPairs:    []string{"FISHER/USD", "FISHER/BTC", "FISHER/ETH"},
        Volume24h:       400_000_000,
        ActiveUsers:     5_000_000,
        IsActive:        true,
        Country:         "USA",
        FoundedYear:     2014,
        FisherListed:    true,
        FisherPair:      "FISHER/USD",
    }
    
    // Uniswap
    Exchanges["uniswap"] = &Exchange{
        ID:           "uniswap",
        Name:         "Uniswap",
        Type:         "dex",
        URL:          "https://app.uniswap.org",
        Fee:          0.3,
        OurFee:       FEE_PERCENT,
        SupportedTokens: []string{"ETH", "USDT", "USDC", "DAI", "FISHER"},
        TradingPairs:    []string{"FISHER/ETH", "FISHER/USDT", "FISHER/USDC"},
        Volume24h:       1_500_000_000,
        ActiveUsers:     5_000_000,
        IsActive:        true,
        Country:         "Decentralized",
        FoundedYear:     2018,
        FisherListed:    true,
        FisherPair:      "FISHER/ETH",
    }
    
    // PancakeSwap
    Exchanges["pancakeswap"] = &Exchange{
        ID:           "pancakeswap",
        Name:         "PancakeSwap",
        Type:         "dex",
        URL:          "https://pancakeswap.finance",
        Fee:          0.25,
        OurFee:       FEE_PERCENT,
        SupportedTokens: []string{"BNB", "CAKE", "BUSD", "USDT", "FISHER"},
        TradingPairs:    []string{"FISHER/BNB", "FISHER/BUSD", "FISHER/USDT"},
        Volume24h:       800_000_000,
        ActiveUsers:     3_000_000,
        IsActive:        true,
        Country:         "Decentralized",
        FoundedYear:     2020,
        FisherListed:    true,
        FisherPair:      "FISHER/BNB",
    }
    
    // Raydium
    Exchanges["raydium"] = &Exchange{
        ID:           "raydium",
        Name:         "Raydium",
        Type:         "dex",
        URL:          "https://raydium.io",
        Fee:          0.25,
        OurFee:       FEE_PERCENT,
        SupportedTokens: []string{"SOL", "RAY", "USDC", "USDT", "FISHER"},
        TradingPairs:    []string{"FISHER/SOL", "FISHER/USDC", "FISHER/RAY"},
        Volume24h:       300_000_000,
        ActiveUsers:     1_000_000,
        IsActive:        true,
        Country:         "Decentralized",
        FoundedYear:     2021,
        FisherListed:    true,
        FisherPair:      "FISHER/SOL",
    }
    
    log.Printf("✅ Загружено %d бирж", len(Exchanges))
}

func initAggregators() {
    // Внешние агрегаторы
    SwapAggregators["1inch"] = &SwapAggregator{
        ID:       "1inch",
        Name:     "1inch Network",
        Fee:      0.1,
        OurFee:   FEE_PERCENT,
        IsActive: true,
    }
    
    SwapAggregators["paraswap"] = &SwapAggregator{
        ID:       "paraswap",
        Name:     "ParaSwap",
        Fee:      0.1,
        OurFee:   FEE_PERCENT,
        IsActive: true,
    }
    
    BridgeAggregators["lifi"] = &BridgeAggregator{
        ID:        "lifi",
        Name:      "LI.FI",
        Fee:       0.1,
        OurFee:    FEE_PERCENT,
        IsActive:  true,
    }
    
    BridgeAggregators["rango"] = &BridgeAggregator{
        ID:        "rango",
        Name:      "Rango Exchange",
        Fee:       0.1,
        OurFee:    FEE_PERCENT,
        IsActive:  true,
    }
    
    // Собственный агрегатор
    FisherAggregator = &FisherAggregator{
        ID:       "fisher",
        Name:     "Fisher Aggregator",
        Fee:      0.1,
        OurFee:   FEE_PERCENT,
        IsActive: true,
    }
    
    log.Printf("✅ Загружено %d агрегаторов", len(SwapAggregators)+len(BridgeAggregators)+1)
}

func initPools() {
    tokens := []string{"BTC", "ETH", "BNB", "SOL", "USDT", "USDC"}
    for i, token := range tokens {
        pool := &Pool{
            ID:       fmt.Sprintf("pool-%d", i+1),
            TokenA:   "FISHER",
            TokenB:   token,
            ReserveA: 1_000_000,
            ReserveB: 1_000_000 * FISHER_PRICE / getPrice(token),
            Fee:      FEE_PERCENT,
            TVL:      1_000_000 * FISHER_PRICE,
            APR:      10 + rand.Float64()*20,
        }
        Pools[pool.ID] = pool
    }
    log.Printf("✅ Загружено %d пулов", len(Pools))
}

func initBridges() {
    chains := []string{"Ethereum", "BSC", "Polygon", "Solana", "Avalanche"}
    id := 1
    for i, from := range chains {
        for j, to := range chains {
            if i != j && i < j {
                bridge := &Bridge{
                    ID:        fmt.Sprintf("bridge-%d", id),
                    FromChain: from,
                    ToChain:   to,
                    Fee:       FEE_PERCENT,
                    IsActive:  true,
                }
                Bridges[bridge.ID] = bridge
                id++
            }
        }
    }
    log.Printf("✅ Загружено %d мостов", len(Bridges))
}

func initNFTs() {
    nfts := []struct {
        name  string
        desc  string
        price float64
    }{
        {"Fisher Genesis", "Первый NFT Fisher Protocol", 1000},
        {"Fisher Gold", "Золотой Fisher", 5000},
        {"Fisher Diamond", "Алмазный Fisher", 10000},
        {"Fisher Legend", "Легендарный Fisher", 50000},
    }
    
    for i, nft := range nfts {
        id := fmt.Sprintf("nft-%d", i+1)
        NFTs[id] = &NFT{
            ID:          id,
            Name:        nft.name,
            Description: nft.desc,
            Image:       fmt.Sprintf("/images/nfts/%d.png", i+1),
            Owner:       YOUR_ADDRESS,
            Creator:     YOUR_ADDRESS,
            Price:       nft.price,
            ForSale:     true,
            Attributes: []Attribute{
                {"Rarity", "Legendary"},
                {"Type", "Collectible"},
            },
        }
    }
    log.Printf("✅ Загружено %d NFT", len(NFTs))
}

func initTestUsers() {
    for i := 1; i <= 5; i++ {
        addr := fmt.Sprintf("0xTestUser%d", i)
        Users[addr] = &User{
            Address:    addr,
            Balance:    1000 * float64(i),
            CreatedAt:  time.Now(),
            LastActive: time.Now(),
            Balances:   make(map[string]float64),
            NFTs:       make([]string, 0),
        }
    }
    log.Printf("✅ Загружено %d тестовых пользователей", len(Users))
}

func getPrice(token string) float64 {
    prices := map[string]float64{
        "BTC":   60000,
        "ETH":   3500,
        "BNB":   600,
        "SOL":   150,
        "USDT":  1,
        "USDC":  1,
        "FISHER": FISHER_PRICE,
    }
    if price, ok := prices[token]; ok {
        return price
    }
    return 100
}

func generateID(prefix string) string {
    data := fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), rand.Int63())
    hash := sha256.Sum256([]byte(data))
    return prefix + "-" + hex.EncodeToString(hash[:])[:8]
}

// ======================================================
// HTTP API
// ======================================================

func startAPI() {
    r := mux.NewRouter()
    
    // CORS
    cors := handlers.CORS(
        handlers.AllowedOrigins([]string{"*"}),
        handlers.AllowedMethods([]string{"GET", "POST", "OPTIONS"}),
        handlers.AllowedHeaders([]string{"Content-Type"}),
    )
    r.Use(cors)
    
    // Информация о сети
    r.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "chainId":     CHAIN_ID,
            "chainName":   CHAIN_NAME,
            "price":       FISHER_PRICE,
            "fee":         FEE_PERCENT,
            "owner":       YOUR_ADDRESS,
            "ownerBtc":    YOUR_BTC_ADDRESS,
            "totalSupply": TotalSupply,
            "version":     VERSION,
        })
    })
    
    // Баланс
    r.HandleFunc("/api/balance/{address}", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        addr := vars["address"]
        
        user := Users[addr]
        w.Header().Set("Content-Type", "application/json")
        if user == nil {
            json.NewEncoder(w).Encode(map[string]float64{"balance": 0})
            return
        }
        json.NewEncoder(w).Encode(user)
    })
    
    // Список бирж
    r.HandleFunc("/api/exchanges", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        
        exchanges := make([]*Exchange, 0, len(Exchanges))
        for _, ex := range Exchanges {
            if ex.FisherListed {
                exchanges = append(exchanges, ex)
            }
        }
        
        json.NewEncoder(w).Encode(exchanges)
    })
    
    // Информация о бирже
    r.HandleFunc("/api/exchanges/{id}", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        id := vars["id"]
        
        exchange, exists := Exchanges[id]
        if !exists {
            http.Error(w, "Exchange not found", http.StatusNotFound)
            return
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(exchange)
    })
    
    // Цена FISHER на бирже
    r.HandleFunc("/api/exchanges/{id}/price", func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        id := vars["id"]
        
        exchange, exists := Exchanges[id]
        if !exists {
            http.Error(w, "Exchange not found", http.StatusNotFound)
            return
        }
        
        if !exchange.FisherListed {
            http.Error(w, "FISHER not listed on this exchange", http.StatusNotFound)
            return
        }
        
        variation := 0.98 + rand.Float64()*0.04
        price := FISHER_PRICE * variation
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "exchange":  exchange.Name,
            "pair":      exchange.FisherPair,
            "price":     price,
            "timestamp": time.Now(),
        })
    })
    
    // Торговля на бирже
    r.HandleFunc("/api/exchanges/trade", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }
        
        var req struct {
            User     string  `json:"user"`
            Exchange string  `json:"exchange"`
            Side     string  `json:"side"`
            Amount   float64 `json:"amount"`
        }
        
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        
        exchange, exists := Exchanges[req.Exchange]
        if !exists {
            http.Error(w, "Exchange not found", http.StatusNotFound)
            return
        }
        
        user, exists := Users[req.User]
        if !exists {
            http.Error(w, "User not found", http.StatusNotFound)
            return
        }
        
        variation := 0.98 + rand.Float64()*0.04
        price := FISHER_PRICE * variation
        
        exchangeFee := req.Amount * price * exchange.TakerFee / 100
        ourFee := req.Amount * price * FEE_PERCENT / 100
        total := req.Amount * price
        
        if req.Side == "buy" {
            if user.Balances["USDT"] < total {
                http.Error(w, "Insufficient USDT balance", http.StatusBadRequest)
                return
            }
            user.Balances["USDT"] -= total
            user.Balance += req.Amount
        } else {
            if user.Balance < req.Amount {
                http.Error(w, "Insufficient FISHER balance", http.StatusBadRequest)
                return
            }
            user.Balance -= req.Amount
            user.Balances["USDT"] += total - exchangeFee - ourFee
        }
        
        YourTradingFees[exchange.ID] += ourFee
        TotalFeesToYou += ourFee
        TotalTrades++
        
        trade := &Trade{
            ID:        generateID("trade"),
            Exchange:  exchange.Name,
            Pair:      exchange.FisherPair,
            Side:      req.Side,
            Price:     price,
            Amount:    req.Amount,
            Total:     total,
            Fee:       exchangeFee,
            OurFee:    ourFee,
            Timestamp: time.Now(),
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(trade)
    })
    
    // Список агрегаторов
    r.HandleFunc("/api/aggregators", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        
        aggregators := make([]map[string]interface{}, 0)
        for _, agg := range SwapAggregators {
            aggregators = append(aggregators, map[string]interface{}{
                "id":      agg.ID,
                "name":    agg.Name,
                "type":    "swap",
                "fee":     agg.Fee,
                "ourFee":  agg.OurFee,
                "isActive": agg.IsActive,
            })
        }
        for _, agg := range BridgeAggregators {
            aggregators = append(aggregators, map[string]interface{}{
                "id":      agg.ID,
                "name":    agg.Name,
                "type":    "bridge",
                "fee":     agg.Fee,
                "ourFee":  agg.OurFee,
                "isActive": agg.IsActive,
            })
        }
        if FisherAggregator != nil && FisherAggregator.IsActive {
            aggregators = append(aggregators, map[string]interface{}{
                "id":      FisherAggregator.ID,
                "name":    FisherAggregator.Name,
                "type":    "fisher",
                "fee":     FisherAggregator.Fee,
                "ourFee":  FisherAggregator.OurFee,
                "isActive": FisherAggregator.IsActive,
            })
        }
        
        json.NewEncoder(w).Encode(aggregators)
    })
    
    // Список пулов
    r.HandleFunc("/api/pools", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(Pools)
    })
    
    // Список мостов
    r.HandleFunc("/api/bridges", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(Bridges)
    })
    
    // Список NFT
    r.HandleFunc("/api/nfts", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(NFTs)
    })
    
    // Статистика
    r.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "totalSupply":      TotalSupply,
            "totalBlocks":      TotalBlocks,
            "totalFees":        TotalFees,
            "totalFeesToYou":   TotalFeesToYou,
            "totalSwaps":       TotalSwaps,
            "totalBridges":     TotalBridges,
            "totalTrades":      TotalTrades,
            "totalMints":       TotalMints,
            "activeUsers":      len(Users),
            "activeExchanges":  len(Exchanges),
            "activePools":      len(Pools),
            "activeBridges":    len(Bridges),
            "activeNFTs":       len(NFTs),
            "yourBalance":      YourBalance,
            "yourExchangeFees": YourExchangeFees,
        })
    })
    
    // Статические файлы
    r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("🚀 Server started on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}

// ======================================================
// MAIN
// ======================================================

func main() {
    // Инициализация
    initAll()
    
    log.Println("╔════════════════════════════════════════════════════╗")
    log.Println("║     🔥 FISHER PROTOCOL - ФИНАЛЬНАЯ ВЕРСИЯ 🔥     ║")
    log.Println("╠════════════════════════════════════════════════════╣")
    log.Printf("║  Chain ID: %s", CHAIN_ID)
    log.Printf("║  Chain Name: %s", CHAIN_NAME)
    log.Printf("║  Ваш адрес: %s", YOUR_ADDRESS)
    log.Printf("║  Ваш BTC: %s", YOUR_BTC_ADDRESS)
    log.Printf("║  Ваш баланс: %.0f FISHER", INITIAL_SUPPLY)
    log.Printf("║  Цена FISHER: $%.0f", FISHER_PRICE)
    log.Printf("║  Комиссия: %.0f%% → ВАМ", FEE_PERCENT)
    log.Printf("║  Бирж с FISHER: %d", len(Exchanges))
    log.Printf("║  Версия: %s", VERSION)
    log.Println("╚════════════════════════════════════════════════════╝")
    
    // Запуск сервера
    startAPI()
}
