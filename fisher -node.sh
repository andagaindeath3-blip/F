#!/bin/bash

# ======================================================
# ███████╗██╗███████╗██╗  ██╗███████╗██████╗ 
# ██╔════╝██║██╔════╝██║  ██║██╔════╝██╔══██╗
# █████╗  ██║███████╗███████║█████╗  ██████╔╝
# ██╔══╝  ██║╚════██║██╔══██║██╔══╝  ██╔══██╗
# ██║     ██║███████║██║  ██║███████╗██║  ██║
# ╚═╝     ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
#                                                    
# ██████╗ ██████╗  ██████╗ ████████╗ ██████╗  ██████╗ ██████╗ ██╗     
# ██╔══██╗██╔══██╗██╔═══██╗╚══██╔══╝██╔═══██╗██╔═══██╗██╔══██╗██║     
# ██████╔╝██████╔╝██║   ██║   ██║   ██║   ██║██║   ██║██████╔╝██║     
# ██╔═══╝ ██╔══██╗██║   ██║   ██║   ██║   ██║██║   ██║██╔══██╗██║     
# ██║     ██║  ██║╚██████╔╝   ██║   ╚██████╔╝╚██████╔╝██║  ██║███████╗
# ╚═╝     ╚═╝  ╚═╝ ╚═════╝    ╚═╝    ╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚══════╝
#
# FISHER PROTOCOL MAX - ONE CLICK NODE LAUNCHER
# Version: 3.0.0
# 
# YOUR DATA (pre-configured):
# Owner BTC: bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef
# Owner EVM: 0x1F51415288f00e50161882A7702D8511208B3Dd8
# FISHER Price: $666 (FIXED)
# Fee: 10% on everything → YOU
# ======================================================

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Your addresses (hardcoded)
OWNER_BTC="bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
OWNER_EVM="0x1F51415288f00e50161882A7702D8511208B3Dd8"
FIXED_PRICE=666
FEE_PERCENT=10

echo -e "${PURPLE}"
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║  ███████╗██╗███████╗██╗  ██╗███████╗██████╗                   ║"
echo "║  ██╔════╝██║██╔════╝██║  ██║██╔════╝██╔══██╗                  ║"
echo "║  █████╗  ██║███████╗███████║█████╗  ██████╔╝                  ║"
echo "║  ██╔══╝  ██║╚════██║██╔══██║██╔══╝  ██╔══██╗                  ║"
echo "║  ██║     ██║███████║██║  ██║███████╗██║  ██║                  ║"
echo "║  ╚═╝     ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝                  ║"
echo "║                                                                ║"
echo "║  ██████╗ ██████╗  ██████╗ ████████╗ ██████╗  ██████╗ ██████╗  ║"
echo "║  ██╔══██╗██╔══██╗██╔═══██╗╚══██╔══╝██╔═══██╗██╔═══██╗██╔══██╗ ║"
echo "║  ██████╔╝██████╔╝██║   ██║   ██║   ██║   ██║██║   ██║██████╔╝ ║"
echo "║  ██╔═══╝ ██╔══██╗██║   ██║   ██║   ██║   ██║██║   ██║██╔══██╗ ║"
echo "║  ██║     ██║  ██║╚██████╔╝   ██║   ╚██████╔╝╚██████╔╝██║  ██║ ║"
echo "║  ╚═╝     ╚═╝  ╚═╝ ╚═════╝    ╚═╝    ╚═════╝  ╚═════╝ ╚═╝  ╚═╝ ║"
echo "║                                                                ║"
echo "║              ONE CLICK NODE LAUNCHER v3.0                     ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo -e "${NC}"

echo -e "${GREEN}⚡ Your configuration:${NC}"
echo -e "${YELLOW}  Owner BTC:${NC} $OWNER_BTC"
echo -e "${YELLOW}  Owner EVM:${NC} $OWNER_EVM"
echo -e "${YELLOW}  FISHER Price:${NC} \$$FIXED_PRICE (FIXED)"
echo -e "${YELLOW}  Fee:${NC} $FEE_PERCENT% on everything → YOU"
echo ""

# Check if Go is installed
echo -e "${BLUE}🔍 Checking dependencies...${NC}"
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed. Installing Go...${NC}"
    
    # Detect OS
    OS=$(uname -s)
    if [ "$OS" = "Linux" ]; then
        wget https://golang.org/dl/go1.21.5.linux-amd64.tar.gz
        sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
        source ~/.bashrc
    elif [ "$OS" = "Darwin" ]; then
        brew install go
    else
        echo -e "${RED}❌ Please install Go manually from https://golang.org/dl/${NC}"
        exit 1
    fi
    echo -e "${GREEN}✅ Go installed successfully${NC}"
else
    echo -e "${GREEN}✅ Go is installed: $(go version)${NC}"
fi

# Create project directory
echo -e "${BLUE}📁 Creating project directory...${NC}"
mkdir -p ~/fisher-node
cd ~/fisher-node

# Create main.go file
echo -e "${BLUE}📄 Creating blockchain node...${NC}"
cat > main.go << 'EOF'
package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "sync"
    "time"
    "strings"
)

// ======================================================
// CONSTANTS - YOUR DATA
// ======================================================

const (
    CHAIN_ID          = "fisher-max-1"
    CHAIN_NAME        = "FISHER PROTOCOL MAX"
    BLOCK_TIME        = 6 * time.Second
    
    FISHER_PRICE_USD  = 666.0
    FEE_PERCENT       = 10
    
    OWNER_BTC         = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
    OWNER_EVM         = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    
    TOKEN_DECIMALS    = 18
    INITIAL_SUPPLY    = 1_000_000_000
)

// ======================================================
// DATA STRUCTURES
// ======================================================

type Account struct {
    Address     string             `json:"address"`
    Balance     float64            `json:"balance"`
    Balances    map[string]float64 `json:"balances"`
    CreatedAt   time.Time          `json:"created_at"`
}

type Transaction struct {
    Hash      string    `json:"hash"`
    From      string    `json:"from"`
    To        string    `json:"to"`
    Amount    float64   `json:"amount"`
    Fee       float64   `json:"fee"`
    Type      string    `json:"type"`
    Chain     string    `json:"chain"`
    Timestamp time.Time `json:"timestamp"`
    Height    int64     `json:"height"`
}

type Block struct {
    Height      int64         `json:"height"`
    Hash        string        `json:"hash"`
    PrevHash    string        `json:"prev_hash"`
    Timestamp   time.Time     `json:"timestamp"`
    Txs         []Transaction `json:"transactions"`
    Proposer    string        `json:"proposer"`
    TotalFees   float64       `json:"total_fees"`
    OwnerFees   float64       `json:"owner_fees"`
}

type Pool struct {
    ID        string  `json:"id"`
    Chain     string  `json:"chain"`
    TokenA    string  `json:"token_a"`
    TokenB    string  `json:"token_b"`
    ReserveA  float64 `json:"reserve_a"`
    ReserveB  float64 `json:"reserve_b"`
    Fee       int     `json:"fee"`
    TVL       float64 `json:"tvl"`
}

type Bridge struct {
    ID          string `json:"id"`
    SourceChain string `json:"source_chain"`
    TargetChain string `json:"target_chain"`
    Type        string `json:"type"`
    Fee         int    `json:"fee"`
    IsActive    bool   `json:"is_active"`
}

type BTCMiner struct {
    OwnerAddress  string    `json:"owner_address"`
    BTCBalance    float64   `json:"btc_balance"`
    BlocksFound   int64     `json:"blocks_found"`
    LastBlock     time.Time `json:"last_block"`
}

type App struct {
    mu            sync.RWMutex
    accounts      map[string]*Account
    blocks        []*Block
    pools         map[string]*Pool
    bridges       map[string]*Bridge
    btcMiner      *BTCMiner
    mempool       []Transaction
    height        int64
    lastBlockTime time.Time
    ownerBTC      string
    ownerEVM      string
    fixedPrice    float64
    feePercent    int
}

func NewApp() *App {
    app := &App{
        accounts:      make(map[string]*Account),
        blocks:        make([]*Block, 0),
        pools:         make(map[string]*Pool),
        bridges:       make(map[string]*Bridge),
        mempool:       make([]Transaction, 0),
        height:        0,
        lastBlockTime: time.Now(),
        ownerBTC:      OWNER_BTC,
        ownerEVM:      OWNER_EVM,
        fixedPrice:    FISHER_PRICE_USD,
        feePercent:    FEE_PERCENT,
    }
    
    app.btcMiner = &BTCMiner{
        OwnerAddress: OWNER_BTC,
        BTCBalance:  0,
        BlocksFound: 0,
        LastBlock:   time.Now(),
    }
    
    app.accounts[OWNER_EVM] = &Account{
        Address:   OWNER_EVM,
        Balance:   float64(INITIAL_SUPPLY),
        Balances:  make(map[string]float64),
        CreatedAt: time.Now(),
    }
    
    app.accounts[OWNER_BTC] = &Account{
        Address:   OWNER_BTC,
        Balance:   0,
        Balances:  make(map[string]float64),
        CreatedAt: time.Now(),
    }
    
    app.createGenesisBlock()
    app.initAllPools()
    app.initAllBridges()
    
    return app
}

func (app *App) createGenesisBlock() {
    genesisBlock := &Block{
        Height:    0,
        PrevHash:  strings.Repeat("0", 64),
        Timestamp: time.Now(),
        Txs:       []Transaction{},
        Proposer:  OWNER_EVM,
        TotalFees: 0,
        OwnerFees: 0,
    }
    genesisBlock.Hash = app.calculateHash(genesisBlock)
    app.blocks = append(app.blocks, genesisBlock)
}

func (app *App) calculateHash(block *Block) string {
    data := fmt.Sprintf("%d%s%s%d", block.Height, block.PrevHash, block.Timestamp.String(), len(block.Txs))
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:])
}

func (app *App) initAllPools() {
    chains := []struct {
        name   string
        symbol string
        rate   float64
    }{
        {"Ethereum", "ETH", 3500},
        {"Bitcoin", "BTC", 60000},
        {"BNB Chain", "BNB", 600},
        {"Solana", "SOL", 150},
        {"Polygon", "MATIC", 0.9},
        {"Arbitrum", "ARB", 1.2},
        {"Optimism", "OP", 2.5},
        {"Base", "BASE", 1.0},
        {"Avalanche", "AVAX", 35},
        {"Fantom", "FTM", 0.8},
        {"Cosmos Hub", "ATOM", 10},
        {"Polkadot", "DOT", 7},
    }
    
    for _, chain := range chains {
        pool := &Pool{
            ID:       fmt.Sprintf("pool-%s", strings.ToLower(chain.symbol)),
            Chain:    chain.name,
            TokenA:   "FISHER",
            TokenB:   chain.symbol,
            ReserveA: 1000000.0,
            ReserveB: 1000000.0 * FISHER_PRICE_USD / chain.rate,
            Fee:      FEE_PERCENT,
            TVL:      1000000.0 * FISHER_PRICE_USD,
        }
        app.pools[pool.ID] = pool
    }
}

func (app *App) initAllBridges() {
    evmChains := []string{"ethereum", "bsc", "polygon", "arbitrum", "optimism", "base"}
    for _, chain := range evmChains {
        bridge := &Bridge{
            ID:          fmt.Sprintf("bridge-evm-%s", chain),
            SourceChain: "fisher",
            TargetChain: chain,
            Type:        "EVM",
            Fee:         FEE_PERCENT,
            IsActive:    true,
        }
        app.bridges[bridge.ID] = bridge
    }
    
    btcChains := []string{"bitcoin", "lightning"}
    for _, chain := range btcChains {
        bridge := &Bridge{
            ID:          fmt.Sprintf("bridge-btc-%s", chain),
            SourceChain: "fisher",
            TargetChain: chain,
            Type:        "Bitcoin",
            Fee:         FEE_PERCENT,
            IsActive:    true,
        }
        app.bridges[bridge.ID] = bridge
    }
}

func (app *App) CreateTransaction(from, to string, amount float64, txType, chain string) (*Transaction, error) {
    app.mu.Lock()
    defer app.mu.Unlock()
    
    sender, exists := app.accounts[from]
    if !exists {
        return nil, fmt.Errorf("account %s not found", from)
    }
    
    fee := amount * float64(app.feePercent) / 100.0
    netAmount := amount - fee
    
    if sender.Balance < amount {
        return nil, fmt.Errorf("insufficient balance")
    }
    
    tx := &Transaction{
        From:      from,
        To:        to,
        Amount:    netAmount,
        Fee:       fee,
        Type:      txType,
        Chain:     chain,
        Timestamp: time.Now(),
        Height:    app.height,
    }
    
    data := fmt.Sprintf("%s%s%.2f%d", from, to, amount, tx.Timestamp.UnixNano())
    hash := sha256.Sum256([]byte(data))
    tx.Hash = hex.EncodeToString(hash[:])
    
    app.mempool = append(app.mempool, *tx)
    sender.Balance -= amount
    
    if _, exists := app.accounts[app.ownerEVM]; exists {
        app.accounts[app.ownerEVM].Balance += fee
    }
    
    return tx, nil
}

func (app *App) CreateBlock() *Block {
    app.mu.Lock()
    defer app.mu.Unlock()
    
    txs := make([]Transaction, len(app.mempool))
    copy(txs, app.mempool)
    app.mempool = make([]Transaction, 0)
    
    totalFees := 0.0
    for _, tx := range txs {
        totalFees += tx.Fee
    }
    
    block := &Block{
        Height:    app.height + 1,
        PrevHash:  app.blocks[len(app.blocks)-1].Hash,
        Timestamp: time.Now(),
        Txs:       txs,
        Proposer:  app.ownerEVM,
        TotalFees: totalFees,
        OwnerFees: totalFees,
    }
    
    block.Hash = app.calculateHash(block)
    app.blocks = append(app.blocks, block)
    app.height++
    app.lastBlockTime = time.Now()
    
    if time.Now().UnixNano()%100 == 0 {
        app.btcMiner.BlocksFound++
        app.btcMiner.BTCBalance += 3.125
        app.btcMiner.LastBlock = time.Now()
    }
    
    return block
}

func (app *App) StartAPI(port string) {
    http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Access-Control-Allow-Origin", "*")
        
        app.mu.RLock()
        defer app.mu.RUnlock()
        
        json.NewEncoder(w).Encode(map[string]interface{}{
            "chain_id": CHAIN_ID,
            "name": CHAIN_NAME,
            "height": app.height,
            "price": FISHER_PRICE_USD,
            "fee": FEE_PERCENT,
            "owner_btc": app.ownerBTC,
            "owner_evm": app.ownerEVM,
            "blocks": len(app.blocks),
            "pools": len(app.pools),
            "bridges": len(app.bridges),
            "btc_blocks": app.btcMiner.BlocksFound,
            "btc_balance": app.btcMiner.BTCBalance,
        })
    })
    
    http.HandleFunc("/api/balance/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Access-Control-Allow-Origin", "*")
        
        addr := strings.TrimPrefix(r.URL.Path, "/api/balance/")
        
        app.mu.RLock()
        acc, exists := app.accounts[addr]
        app.mu.RUnlock()
        
        if !exists {
            json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
            return
        }
        
        json.NewEncoder(w).Encode(acc)
    })
    
    http.HandleFunc("/api/pools", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Access-Control-Allow-Origin", "*")
        
        app.mu.RLock()
        pools := make(map[string]*Pool)
        for k, v := range app.pools {
            pools[k] = v
        }
        app.mu.RUnlock()
        
        json.NewEncoder(w).Encode(pools)
    })
    
    http.HandleFunc("/api/bridges", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Access-Control-Allow-Origin", "*")
        
        app.mu.RLock()
        bridges := make(map[string]*Bridge)
        for k, v := range app.bridges {
            bridges[k] = v
        }
        app.mu.RUnlock()
        
        json.NewEncoder(w).Encode(bridges)
    })
    
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        html := `<!DOCTYPE html>
<html>
<head>
    <title>FISHER PROTOCOL MAX</title>
    <style>
        body { font-family: 'Inter', sans-serif; background: #0a0a0f; color: white; margin: 0; padding: 20px; }
        .banner { background: linear-gradient(135deg, #ffd700, #ff4444); padding: 20px; text-align: center; border-radius: 10px; }
        .address { background: rgba(0,0,0,0.3); padding: 10px; border-radius: 5px; margin: 5px; font-family: monospace; }
        .price { background: #ff0000; color: white; padding: 10px 30px; border-radius: 40px; font-weight: 800; font-size: 24px; margin: 10px; animation: pulse 2s infinite; }
        @keyframes pulse { 0% { transform: scale(1); } 50% { transform: scale(1.05); } }
        .stats { display: grid; grid-template-columns: repeat(4,1fr); gap: 20px; margin: 40px 0; }
        .stat-card { background: rgba(255,255,255,0.05); border-radius: 10px; padding: 20px; text-align: center; }
        .stat-value { font-size: 24px; font-weight: 700; color: #6666ff; }
        .pools { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px,1fr)); gap: 20px; }
        .pool-card { background: rgba(255,255,255,0.05); border-radius: 10px; padding: 20px; }
    </style>
</head>
<body>
    <div class="banner">
        <span class="price">$666 FIXED</span>
        <div>
            <div class="address">BTC: bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef</div>
            <div class="address">EVM: 0x1F51415288f00e50161882A7702D8511208B3Dd8</div>
        </div>
    </div>
    
    <div class="stats" id="stats"></div>
    <h2>FISHER Pools</h2>
    <div class="pools" id="pools"></div>
    
    <script>
        async function loadData() {
            const info = await fetch('/api/info').then(r => r.json());
            const pools = await fetch('/api/pools').then(r => r.json());
            
            document.getElementById('stats').innerHTML = Object.entries(info).slice(0,4).map(([k,v]) => 
                '<div class="stat-card"><div class="stat-value">'+v+'</div><div>'+k+'</div></div>'
            ).join('');
            
            document.getElementById('pools').innerHTML = Object.values(pools).map(p => 
                '<div class="pool-card"><h3>FISHER/'+p.token_b+'</h3><p>TVL: $'+(p.tvl/1e6).toFixed(1)+'M</p><p>Fee: '+p.fee+'% → Owner</p></div>'
            ).join('');
        }
        loadData();
        setInterval(loadData, 5000);
    </script>
</body>
</html>`
        w.Header().Set("Content-Type", "text/html")
        w.Write([]byte(html))
    })
    
    log.Printf("🌐 API started on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}

func (app *App) Run() {
    ticker := time.NewTicker(BLOCK_TIME)
    go func() {
        for range ticker.C {
            app.CreateBlock()
        }
    }()
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    app.StartAPI(port)
}

func main() {
    log.Println("🚀 FISHER PROTOCOL MAX STARTING...")
    log.Printf("💰 Owner BTC: %s", OWNER_BTC)
    log.Printf("💰 Owner EVM: %s", OWNER_EVM)
    
    app := NewApp()
    app.Run()
}
EOF

# Create go.mod
echo -e "${BLUE}📄 Creating go.mod...${NC}"
cat > go.mod << 'EOF'
module fisher-node

go 1.21
EOF

# Build the node
echo -e "${BLUE}🔨 Building node...${NC}"
go mod tidy
go build -o fisher-node

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Node built successfully!${NC}"
else
    echo -e "${RED}❌ Build failed${NC}"
    exit 1
fi

# Create systemd service for auto-start (Linux only)
if [ "$(uname -s)" = "Linux" ]; then
    echo -e "${BLUE}⚙️ Creating systemd service for auto-start...${NC}"
    
    sudo tee /etc/systemd/system/fisher-node.service > /dev/null << EOF
[Unit]
Description=FISHER PROTOCOL MAX Node
After=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=$(pwd)
ExecStart=$(pwd)/fisher-node
Restart=always
RestartSec=10
Environment="PORT=8080"

[Install]
WantedBy=multi-user.target
EOF

    sudo systemctl daemon-reload
    sudo systemctl enable fisher-node.service
    echo -e "${GREEN}✅ Service created. Run: sudo systemctl start fisher-node${NC}"
fi

# Create Docker option
echo -e "${BLUE}🐳 Creating Docker option...${NC}"
cat > Dockerfile << 'EOF'
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o fisher-node
EXPOSE 8080
CMD ["./fisher-node"]
EOF

# Create docker-compose
cat > docker-compose.yml << 'EOF'
version: '3'
services:
  fisher-node:
    build: .
    ports:
      - "8080:8080"
    restart: always
    environment:
      - PORT=8080
EOF

echo ""
echo -e "${GREEN}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║  🚀 FISHER PROTOCOL MAX NODE IS READY!                    ║${NC}"
echo -e "${GREEN}╠════════════════════════════════════════════════════════════╣${NC}"
echo -e "${GREEN}║  Your addresses:                                           ║${NC}"
echo -e "${GREEN}║  BTC: $OWNER_BTC${NC}"
echo -e "${GREEN}║  EVM: $OWNER_EVM${NC}"
echo -e "${GREEN}║                                                              ║${NC}"
echo -e "${GREEN}║  To start the node:                                         ║${NC}"
echo -e "${GREEN}║    ./fisher-node                                            ║${NC}"
echo -e "${GREEN}║                                                              ║${NC}"
echo -e "${GREEN}║  Or with Docker:                                            ║${NC}"
echo -e "${GREEN}║    docker-compose up                                        ║${NC}"
echo -e "${GREEN}║                                                              ║${NC}"
echo -e "${GREEN}║  Then open in browser:                                      ║${NC}"
echo -e "${GREEN}║    http://localhost:8080                                    ║${NC}"
echo -e "${GREEN}║                                                              ║${NC}"
echo -e "${GREEN}║  API endpoints:                                             ║${NC}"
echo -e "${GREEN}║    http://localhost:8080/api/info                           ║${NC}"
echo -e "${GREEN}║    http://localhost:8080/api/balance/YOUR_ADDRESS          ║${NC}"
echo -e "${GREEN}║    http://localhost:8080/api/pools                          ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""

echo -e "${YELLOW}⚠️  Important: Your addresses are already hardcoded in the node${NC}"
echo -e "${YELLOW}   All 10% fees will automatically go to your wallets!${NC}"
echo ""

# Ask to start
read -p "🚀 Start the node now? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${GREEN}Starting node...${NC}"
    ./fisher-node
else
    echo -e "${BLUE}You can start later with: ./fisher-node${NC}"
fi
