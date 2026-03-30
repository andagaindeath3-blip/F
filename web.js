// Web3 Integration for Fisher Protocol

class FisherWeb3 {
    constructor() {
        this.web3 = null;
        this.account = null;
        this.chainId = null;
        this.ownerBTC = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef";
        this.ownerEVM = "0x1F51415288f00e50161882A7702D8511208B3Dd8";
    }

    async init() {
        if (window.ethereum) {
            this.web3 = new Web3(window.ethereum);
            try {
                await window.ethereum.request({ method: 'eth_requestAccounts' });
                const accounts = await this.web3.eth.getAccounts();
                this.account = accounts[0];
                this.chainId = await this.web3.eth.getChainId();
                
                // Add Fisher Network to MetaMask
                await this.addFisherNetwork();
                
                return true;
            } catch (error) {
                console.error('User denied account access');
                return false;
            }
        } else if (window.web3) {
            this.web3 = new Web3(window.web3.currentProvider);
            return true;
        } else {
            console.log('No web3 detected');
            return false;
        }
    }

    async addFisherNetwork() {
        const fisherNetwork = {
            chainId: '0x' + (1337).toString(16),
            chainName: 'FISHER PROTOCOL MAX',
            nativeCurrency: {
                name: 'FISHER',
                symbol: 'FISHER',
                decimals: 18
            },
            rpcUrls: ['https://rpc.fisherprotocol.com'],
            blockExplorerUrls: ['https://explorer.fisherprotocol.com']
        };

        try {
            await window.ethereum.request({
                method: 'wallet_addEthereumChain',
                params: [fisherNetwork]
            });
        } catch (error) {
            console.error('Error adding network:', error);
        }
    }

    async getBalance(address) {
        if (!this.web3) return 0;
        const balance = await this.web3.eth.getBalance(address);
        return this.web3.utils.fromWei(balance, 'ether');
    }

    async sendTransaction(to, amount) {
        if (!this.web3 || !this.account) {
            throw new Error('Not connected');
        }

        const tx = {
            from: this.account,
            to: to,
            value: this.web3.utils.toWei(amount.toString(), 'ether'),
            gas: 21000
        };

        return await this.web3.eth.sendTransaction(tx);
    }
}

// Initialize
const fisherWeb3 = new FisherWeb3();

// Expose globally
window.fisherWeb3 = fisherWeb3;
