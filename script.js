// ======================================================
// GLOBAL CONFIGURATION
// ======================================================

const API_URL = window.location.origin;
const OWNER_BTC = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef";
const OWNER_EVM = "0x1F51415288f00e50161882A7702D8511208B3Dd8";
const FIXED_PRICE = 666;
const FEE_PERCENT = 10;

// ======================================================
// UTILITY FUNCTIONS
// ======================================================

function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(() => {
        showNotification('✅ Address copied to clipboard!');
    });
}

function showNotification(message) {
    const notification = document.createElement('div');
    notification.className = 'notification';
    notification.textContent = message;
    notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        background: linear-gradient(135deg, #6666ff, #ff4444);
        color: white;
        padding: 1rem 2rem;
        border-radius: 2rem;
        z-index: 9999;
        animation: slideIn 0.3s ease;
    `;
    document.body.appendChild(notification);
    setTimeout(() => notification.remove(), 3000);
}

// ======================================================
// WALLET CONNECTION
// ======================================================

async function connectWallet() {
    if (typeof window.ethereum !== 'undefined') {
        try {
            const accounts = await window.ethereum.request({ 
                method: 'eth_requestAccounts' 
            });
            showNotification(`✅ Connected: ${accounts[0].substring(0,10)}...`);
            localStorage.setItem('wallet', accounts[0]);
        } catch (error) {
            showNotification('❌ Failed to connect wallet');
        }
    } else {
        showNotification('⚠️ Please install MetaMask');
        window.open('https://metamask.io/download.html', '_blank');
    }
}

// ======================================================
// API CALLS
// ======================================================

async function fetchAPI(endpoint) {
    try {
        const response = await fetch(`${API_URL}${endpoint}`);
        if (!response.ok) throw new Error('API error');
        return await response.json();
    } catch (error) {
        console.error('API Error:', error);
        return null;
    }
}

async function loadStats() {
    const info = await fetchAPI('/api/info');
    if (!info) return;

    const statsHTML = `
        <div class="stat-card">
            <div class="stat-icon"><i class="fas fa-coins"></i></div>
            <div class="stat-value">$${info.price}</div>
            <div class="stat-label">FISHER Fixed Price</div>
        </div>
        <div class="stat-card">
            <div class="stat-icon"><i class="fas fa-percent"></i></div>
            <div class="stat-value">${info.fee}%</div>
            <div class="stat-label">Global Fee → Owner</div>
        </div>
        <div class="stat-card">
            <div class="stat-icon"><i class="fas fa-link"></i></div>
            <div class="stat-value">${info.chains}</div>
            <div class="stat-label">Blockchains</div>
        </div>
        <div class="stat-card">
            <div class="stat-icon"><i class="fas fa-cube"></i></div>
            <div class="stat-value">${info.height}</div>
            <div class="stat-label">Block Height</div>
        </div>
    `;
    
    document.getElementById('stats').innerHTML = statsHTML;
}

async function loadBTCMiner() {
    const btc = await fetchAPI('/api/btc');
    if (!btc) return;

    const btcValue = (btc.btc_balance * 60000).toFixed(0);
    
    const btcHTML = `
        <div class="btc-icon">
            <i class="fab fa-bitcoin"></i>
        </div>
        <div class="btc-info">
            <h3>Real Bitcoin Mining for Owner</h3>
            <div class="btc-address">
                ${btc.owner_address}
                <button class="copy-btn" onclick="copyToClipboard('${btc.owner_address}')">
                    <i class="far fa-copy"></i>
                </button>
            </div>
            <p style="color: #f7931a; margin-top: 0.5rem;">
                <i class="fas fa-check-circle"></i> All mining rewards sent to this address
            </p>
        </div>
        <div class="btc-stats">
            <div class="stat">
                <div class="value">${btc.btc_balance.toFixed(3)} BTC</div>
                <div class="label">Mined</div>
            </div>
            <div class="stat">
                <div class="value">$${btcValue}</div>
                <div class="label">Value</div>
            </div>
            <div class="stat">
                <div class="value">${btc.blocks_found}</div>
                <div class="label">Blocks</div>
            </div>
        </div>
    `;
    
    document.getElementById('btc-miner').innerHTML = btcHTML;
}

async function loadPools() {
    const pools = await fetchAPI('/api/pools');
    if (!pools) return;

    let poolsHTML = '';
    Object.values(pools).forEach(pool => {
        poolsHTML += `
            <div class="pool-card">
                <div class="pool-header">
                    <div class="pool-icon"><i class="fas fa-coins"></i></div>
                    <div>
                        <div class="pool-name">FISHER/${pool.token_b}</div>
                        <div class="pool-chain">${pool.chain}</div>
                    </div>
                </div>
                <div class="pool-stats">
                    <div class="pool-stat">
                        <div class="pool-stat-value">$${(pool.tvl/1000000).toFixed(1)}M</div>
                        <div class="pool-stat-label">TVL</div>
                    </div>
                    <div class="pool-stat">
                        <div class="pool-stat-value">${(pool.reserve_a/1000000).toFixed(1)}M</div>
                        <div class="pool-stat-label">FISHER</div>
                    </div>
                </div>
                <div class="pool-fee">Fee ${pool.fee}% → Owner</div>
                <button class="swap-button" onclick="swap('${pool.id}')">
                    Swap FISHER ↔ ${pool.token_b}
                </button>
            </div>
        `;
    });
    
    document.getElementById('pools').innerHTML = poolsHTML;
}

async function loadBridges() {
    const bridges = await fetchAPI('/api/bridges');
    if (!bridges) return;

    let bridgesHTML = '';
    Object.values(bridges).forEach(bridge => {
        bridgesHTML += `
            <div class="bridge-card">
                <div class="bridge-icon"><i class="fas fa-link"></i></div>
                <div>
                    <div class="bridge-name">${bridge.id}</div>
                    <div class="bridge-type">${bridge.type}</div>
                    <small>Fee: ${bridge.fee}%</small>
                </div>
            </div>
        `;
    });
    
    document.getElementById('bridges').innerHTML = bridgesHTML;
}

// ======================================================
// SWAP FUNCTION
// ======================================================

async function swap(poolId) {
    const amount = prompt('Enter amount in FISHER:');
    if (!amount) return;

    showNotification(`🔄 Swapping ${amount} FISHER in pool ${poolId}\n10% fee goes to owner`);
}

// ======================================================
// INITIALIZATION
// ======================================================

document.addEventListener('DOMContentLoaded', () => {
    loadStats();
    loadBTCMiner();
    loadPools();
    loadBridges();
    
    // Refresh every 30 seconds
    setInterval(() => {
        loadStats();
        loadBTCMiner();
        loadPools();
        loadBridges();
    }, 30000);
});
