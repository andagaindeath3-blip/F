// ======================================================
// FISHER PROTOCOL - API CLIENT
// ======================================================

class FisherAPI {
    constructor(baseURL = FISHER_CONFIG.API_URL) {
        this.baseURL = baseURL;
    }

    // ========== ОСНОВНЫЕ МЕТОДЫ ==========

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const defaultOptions = {
            headers: {
                'Content-Type': 'application/json',
            },
        };

        const mergedOptions = { ...defaultOptions, ...options };

        try {
            const response = await fetch(url, mergedOptions);
            
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            
            const data = await response.json();
            return { success: true, data };
        } catch (error) {
            console.error('API Error:', error);
            return { success: false, error: error.message };
        }
    }

    // ========== ИНФОРМАЦИЯ О СЕТИ ==========

    async getInfo() {
        return this.request('/api/info');
    }

    async getStats() {
        return this.request('/api/stats');
    }

    // ========== БАЛАНСЫ ==========

    async getBalance(address) {
        return this.request(`/api/balance/${address}`);
    }

    // ========== ТРАНЗАКЦИИ ==========

    async getTransactions(address, limit = 50) {
        return this.request(`/api/transactions/${address}?limit=${limit}`);
    }

    async sendTransaction(from, to, amount, type = 'transfer') {
        return this.request('/api/tx', {
            method: 'POST',
            body: JSON.stringify({ from, to, amount, type })
        });
    }

    // ========== БЛОКИ ==========

    async getBlocks(limit = 20) {
        return this.request(`/api/blocks?limit=${limit}`);
    }

    async getBlock(height) {
        return this.request(`/api/block/${height}`);
    }

    // ========== ПУЛЫ ==========

    async getPools() {
        return this.request('/api/pools');
    }

    async getPool(id) {
        return this.request(`/api/pools/${id}`);
    }

    // ========== МОСТЫ ==========

    async getBridges() {
        return this.request('/api/bridges');
    }

    // ========== NFT ==========

    async getNFTs() {
        return this.request('/api/nfts');
    }

    async getNFT(id) {
        return this.request(`/api/nfts/${id}`);
    }

    // ========== СТЕЙКИНГ ==========

    async getStakes(address) {
        return this.request(`/api/stakes/${address}`);
    }

    async stake(address, amount) {
        return this.request('/api/stake', {
            method: 'POST',
            body: JSON.stringify({ address, amount })
        });
    }

    async unstake(address, amount) {
        return this.request('/api/unstake', {
            method: 'POST',
            body: JSON.stringify({ address, amount })
        });
    }

    async claimRewards(address) {
        return this.request('/api/stake/claim', {
            method: 'POST',
            body: JSON.stringify({ address })
        });
    }

    // ========== МАЙНИНГ ==========

    async getMiners() {
        return this.request('/api/miners');
    }

    async getMiner(address) {
        return this.request(`/api/miners/${address}`);
    }

    // ========== БИРЖИ ==========

    async getExchanges() {
        return this.request('/api/exchanges');
    }

    async getExchange(id) {
        return this.request(`/api/exchanges/${id}`);
    }

    async getExchangePrice(id, pair) {
        return this.request(`/api/exchanges/${id}/price?pair=${pair}`);
    }

    async getBestPrice(pair) {
        return this.request(`/api/exchanges/best-price?pair=${pair}`);
    }

    async trade(data) {
        return this.request('/api/exchanges/trade', {
            method: 'POST',
            body: JSON.stringify(data)
        });
    }

    // ========== АГРЕГАТОР ==========

    async getAggregators() {
        return this.request('/api/aggregators');
    }

    async getSwapQuote(fromToken, toToken, amount) {
        return this.request(`/api/aggregator/swap-quote?from=${fromToken}&to=${toToken}&amount=${amount}`);
    }

    async getBridgeQuote(fromChain, toChain, token, amount) {
        return this.request(`/api/aggregator/bridge-quote?fromChain=${fromChain}&toChain=${toChain}&token=${token}&amount=${amount}`);
    }

    // ========== FREE MINT ==========

    async freeMint(address, referrer = '') {
        return this.request('/api/free-mint', {
            method: 'POST',
            body: JSON.stringify({ address, referrer })
        });
    }

    // ========== УТИЛИТЫ ==========

    async getNetworkInfo() {
        return {
            chainId: FISHER_CONFIG.CHAIN_ID,
            chainName: FISHER_CONFIG.CHAIN_NAME,
            price: FISHER_CONFIG.FISHER_PRICE,
            fee: FISHER_CONFIG.FEE_PERCENT,
            owner: FISHER_CONFIG.OWNER_EVM,
            ownerBtc: FISHER_CONFIG.OWNER_BTC
        };
    }

    async addNetworkToWallet() {
        if (!window.ethereum) {
            return { success: false, error: 'No web3 provider' };
        }

        try {
            await window.ethereum.request({
                method: 'wallet_addEthereumChain',
                params: [{
                    chainId: '0x' + (666).toString(16),
                    chainName: FISHER_CONFIG.CHAIN_NAME,
                    nativeCurrency: {
                        name: 'FISHER',
                        symbol: 'FISHER',
                        decimals: 18
                    },
                    rpcUrls: ['https://rpc.fisherprotocol.com'],
                    blockExplorerUrls: ['https://explorer.fisherprotocol.com']
                }]
            });
            return { success: true };
        } catch (error) {
            return { success: false, error: error.message };
        }
    }
}

// Создаем глобальный экземпляр API
const api = new FisherAPI();

// Экспортируем для использования в других файлах
window.api = api;
