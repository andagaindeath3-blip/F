// ======================================================
// FISHER PROTOCOL - MAIN SCRIPT
// ======================================================

// Инициализация при загрузке страницы
document.addEventListener('DOMContentLoaded', async () => {
    console.log('Fisher Protocol website loaded');
    
    // Загружаем живую статистику
    loadLiveStats();
    
    // Загружаем последние блоки
    loadRecentBlocks();
    
    // Загружаем топ биржи
    loadTopExchanges();
    
    // Загружаем пулы
    loadPools();
    
    // Обновляем статистику каждые 10 секунд
    setInterval(loadLiveStats, 10000);
    setInterval(loadRecentBlocks, 15000);
    setInterval(loadTopExchanges, 30000);
});

// Загрузка живой статистики
async function loadLiveStats() {
    const result = await api.getStats();
    if (!result.success) return;
    
    const stats = result.data;
    
    const elements = {
        blockHeight: document.getElementById('blockHeight'),
        totalTxs: document.getElementById('totalTxs'),
        activeUsers: document.getElementById('activeUsers'),
        totalSupply: document.getElementById('totalSupply')
    };
    
    if (elements.blockHeight) elements.blockHeight.textContent = formatNumber(stats.totalBlocks || 0);
    if (elements.totalTxs) elements.totalTxs.textContent = formatNumber(stats.totalTransactions || 0);
    if (elements.activeUsers) elements.activeUsers.textContent = formatNumber(stats.activeUsers || 0);
    if (elements.totalSupply) elements.totalSupply.textContent = formatNumber(stats.totalSupply || FISHER_CONFIG.INITIAL_SUPPLY);
}

// Загрузка последних блоков
async function loadRecentBlocks() {
    const result = await api.getBlocks(10);
    if (!result.success) return;
    
    const tbody = document.getElementById('blocks-list');
    if (!tbody) return;
    
    tbody.innerHTML = result.data.map(block => `
        <tr>
            <td>#${formatNumber(block.height)}</td>
            <td>${formatAddress(block.hash)}</td>
            <td>${formatDate(block.timestamp)}</td>
            <td>${block.txs?.length || 0}</td>
            <td>${formatNumber(block.reward)} FISHER</td>
        </tr>
    `).join('');
}

// Загрузка топ бирж
async function loadTopExchanges() {
    const result = await api.getExchanges();
    if (!result.success) return;
    
    const exchanges = result.data.slice(0, 5);
    
    const tbody = document.getElementById('exchanges-list');
    if (!tbody) return;
    
    tbody.innerHTML = exchanges.map(ex => `
        <tr>
            <td>${ex.name}</td>
            <td>${ex.fisherPair || 'FISHER/USDT'}</td>
            <td>$${formatNumber(ex.price || FISHER_CONFIG.FISHER_PRICE)}</td>
            <td>$${formatNumber(ex.volume24h / 1000000)}M</td>
            <td>
                <button class="btn-small" onclick="trade('${ex.id}')">Trade</button>
                <button class="btn-small" onclick="viewExchange('${ex.id}')">View</button>
            </td>
        </tr>
    `).join('');
}

// Загрузка пулов
async function loadPools() {
    const result = await api.getPools();
    if (!result.success) return;
    
    const pools = Object.values(result.data).slice(0, 6);
    
    const container = document.getElementById('topPools');
    if (!container) return;
    
    container.innerHTML = pools.map(pool => `
        <div class="pool-item" onclick="swap('${pool.id}')">
            <div class="pool-info">
                <span class="pool-pair">FISHER/${pool.tokenB}</span>
                <span class="pool-tvl">TVL: $${formatNumber(pool.tvl / 1000000)}M</span>
            </div>
            <div class="pool-apr">APR: ${formatNumber(pool.apr)}%</div>
        </div>
    `).join('');
}

// Торговля на бирже
window.trade = function(exchangeId) {
    window.location.href = `/exchanges?trade=${exchangeId}`;
};

// Просмотр биржи
window.viewExchange = function(exchangeId) {
    window.location.href = `/exchanges?id=${exchangeId}`;
};

// Свап
window.swap = function(poolId) {
    window.location.href = `/swap?pool=${poolId}`;
};

// Free Mint
window.freeMint = async function() {
    if (!window.currentWallet) {
        showNotification('Please connect wallet first', 'error');
        openReownModal();
        return;
    }
    
    const result = await api.freeMint(window.currentWallet.address);
    
    if (result.success) {
        showNotification(`✅ Successfully minted ${result.data.amount} FISHER!`, 'success');
        refreshBalance();
    } else {
        showNotification(result.error || 'Failed to mint', 'error');
    }
};

// Обновление статистики на дашборде
if (window.location.pathname.includes('dashboard')) {
    // Дополнительная логика для дашборда
}

// Обновление страницы кошелька
if (window.location.pathname.includes('wallet')) {
    if (window.currentWallet) {
        document.getElementById('connected-wallet').style.display = 'block';
        document.getElementById('wallet-address').textContent = window.currentWallet.address;
        document.getElementById('wallet-balance').textContent = `${formatNumber(window.currentWallet.balance)} FISHER`;
        document.getElementById('fisher-balance').textContent = formatNumber(window.currentWallet.balance);
        document.getElementById('fisher-value').textContent = formatCurrency(window.currentWallet.balance * FISHER_CONFIG.FISHER_PRICE);
    }
}
