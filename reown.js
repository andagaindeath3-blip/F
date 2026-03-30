// ======================================================
// REOWN (WALLETCONNECT) КОНФИГУРАЦИЯ
// ======================================================

// Ваш Reown Project ID (получите на https://cloud.reown.com)
const REOWN_PROJECT_ID = 'your-project-id-here'; // Замените на ваш реальный Project ID

// Настройки сети Fisher Protocol
const FISHER_NETWORK = {
    chainId: '0x' + (666).toString(16),
    chainIdDecimal: 666,
    chainName: 'Fisher Protocol',
    nativeCurrency: {
        name: 'FISHER',
        symbol: 'FISHER',
        decimals: 18
    },
    rpcUrls: ['https://rpc.fisherprotocol.com', 'http://localhost:8545'],
    blockExplorerUrls: ['https://explorer.fisherprotocol.com']
};

// Все поддерживаемые кошельки
const SUPPORTED_WALLETS = [
    {
        id: 'metamask',
        name: 'MetaMask',
        icon: '/images/wallets/metamask.svg',
        color: '#f6851b',
        deepLink: 'https://metamask.app.link/dapp/' + window.location.host,
        type: 'browser'
    },
    {
        id: 'trust',
        name: 'Trust Wallet',
        icon: '/images/wallets/trust.svg',
        color: '#3375bb',
        deepLink: 'https://link.trustwallet.com/open_url?coin_id=60&url=' + encodeURIComponent(window.location.href),
        type: 'mobile'
    },
    {
        id: 'coinbase',
        name: 'Coinbase Wallet',
        icon: '/images/wallets/coinbase.svg',
        color: '#0052ff',
        deepLink: 'https://go.cb-w.com/dapp?cb_url=' + encodeURIComponent(window.location.href),
        type: 'all'
    },
    {
        id: 'rainbow',
        name: 'Rainbow',
        icon: '/images/wallets/rainbow.svg',
        color: '#001a4d',
        deepLink: 'https://rnbwapp.com/dapp/' + window.location.host,
        type: 'mobile'
    },
    {
        id: 'ledger',
        name: 'Ledger',
        icon: '/images/wallets/ledger.svg',
        color: '#000000',
        type: 'hardware'
    },
    {
        id: 'trezor',
        name: 'Trezor',
        icon: '/images/wallets/trezor.svg',
        color: '#1c1c1c',
        type: 'hardware'
    },
    {
        id: 'argent',
        name: 'Argent',
        icon: '/images/wallets/argent.svg',
        color: '#ff875b',
        deepLink: 'https://argent.link/app',
        type: 'mobile'
    },
    {
        id: 'gnosis',
        name: 'Gnosis Safe',
        icon: '/images/wallets/gnosis.svg',
        color: '#001428',
        type: 'smart'
    },
    {
        id: 'safe',
        name: 'Safe',
        icon: '/images/wallets/safe.svg',
        color: '#12ff80',
        type: 'smart'
    },
    {
        id: 'tokenpocket',
        name: 'TokenPocket',
        icon: '/images/wallets/tokenpocket.svg',
        color: '#2980fe',
        deepLink: 'https://tokenpocket-gm.com/dapp/' + window.location.host,
        type: 'mobile'
    },
    {
        id: 'imtoken',
        name: 'imToken',
        icon: '/images/wallets/imtoken.svg',
        color: '#118be0',
        deepLink: 'imtokenv2://navigate?screen=Browser&url=' + encodeURIComponent(window.location.href),
        type: 'mobile'
    },
    {
        id: 'safepal',
        name: 'SafePal',
        icon: '/images/wallets/safepal.svg',
        color: '#0066e0',
        deepLink: 'https://link.safepal.com/dapp?url=' + encodeURIComponent(window.location.href),
        type: 'mobile'
    },
    {
        id: 'mathwallet',
        name: 'MathWallet',
        icon: '/images/wallets/mathwallet.svg',
        color: '#1b1c28',
        deepLink: 'mathwallet://mathwallet.org?action=dapp&url=' + encodeURIComponent(window.location.href),
        type: 'all'
    },
    {
        id: 'okx',
        name: 'OKX Wallet',
        icon: '/images/wallets/okx.svg',
        color: '#000000',
        deepLink: 'https://www.okx.com/download',
        type: 'all'
    },
    {
        id: 'bitkeep',
        name: 'BitKeep',
        icon: '/images/wallets/bitkeep.svg',
        color: '#7524f0',
        deepLink: 'bitkeep://app.bitkeep.com/dapp?url=' + encodeURIComponent(window.location.href),
        type: 'all'
    },
    {
        id: 'rabby',
        name: 'Rabby',
        icon: '/images/wallets/rabby.svg',
        color: '#8762f2',
        type: 'browser'
    },
    {
        id: 'frame',
        name: 'Frame',
        icon: '/images/wallets/frame.svg',
        color: '#222222',
        type: 'browser'
    },
    {
        id: 'exodus',
        name: 'Exodus',
        icon: '/images/wallets/exodus.svg',
        color: '#1f1f2b',
        deepLink: 'exodus://exodus.com/dapp?url=' + encodeURIComponent(window.location.href),
        type: 'all'
    },
    {
        id: 'atomic',
        name: 'Atomic Wallet',
        icon: '/images/wallets/atomic.svg',
        color: '#118be0',
        type: 'desktop'
    },
    {
        id: 'guarda',
        name: 'Guarda',
        icon: '/images/wallets/guarda.svg',
        color: '#00acd7',
        type: 'all'
    },
    {
        id: 'walletconnect',
        name: 'WalletConnect',
        icon: '/images/wallets/walletconnect.svg',
        color: '#3b99fc',
        type: 'protocol'
    }
];

// Инициализация WalletConnect Modal
let walletConnectModal;

function initReown() {
    walletConnectModal = new WalletConnectModal({
        projectId: REOWN_PROJECT_ID,
        themeMode: 'dark',
        themeVariables: {
            '--wcm-z-index': '9999',
            '--wcm-accent-color': '#6366f1',
            '--wcm-background-color': '#1a1b2e',
            '--wcm-color-bg-1': '#1a1b2e',
            '--wcm-color-bg-2': '#25263b',
            '--wcm-color-bg-3': '#2f3045',
            '--wcm-color-fg-1': '#ffffff',
            '--wcm-color-fg-2': '#9ca3af',
            '--wcm-color-fg-3': '#6b7280'
        }
    });
    
    // Загружаем список кошельков
    loadWalletsList();
    
    // Проверяем сохраненную сессию
    checkSavedSession();
    
    console.log('✅ Reown initialized');
}

// Загрузка списка кошельков
function loadWalletsList() {
    const walletsContainer = document.getElementById('reownWallets');
    if (!walletsContainer) return;
    
    walletsContainer.innerHTML = '';
    
    SUPPORTED_WALLETS.forEach(wallet => {
        const walletElement = document.createElement('div');
        walletElement.className = 'wallet-option';
        walletElement.setAttribute('data-wallet-id', wallet.id);
        walletElement.onclick = () => connectWallet(wallet.id);
        
        walletElement.innerHTML = `
            <img src="${wallet.icon}" alt="${wallet.name}" onerror="this.src='https://via.placeholder.com/40?text=${wallet.name.charAt(0)}'">
            <span>${wallet.name}</span>
            <span class="wallet-type">${wallet.type}</span>
        `;
        
        walletsContainer.appendChild(walletElement);
    });
    
    // Также загружаем в сетку на главной
    const walletsGrid = document.getElementById('walletsGrid');
    if (walletsGrid) {
        walletsGrid.innerHTML = '';
        SUPPORTED_WALLETS.slice(0, 12).forEach(wallet => {
            const card = document.createElement('div');
            card.className = 'wallet-card';
            card.onclick = () => connectWallet(wallet.id);
            
            card.innerHTML = `
                <img src="${wallet.icon}" alt="${wallet.name}">
                <span>${wallet.name}</span>
            `;
            
            walletsGrid.appendChild(card);
        });
    }
}

// Проверка сохраненной сессии
function checkSavedSession() {
    const savedSession = loadFromStorage('fisher-wallet-session');
    if (savedSession && savedSession.connected && savedSession.expiresAt > Date.now()) {
        updateWalletUI(savedSession);
        window.currentWallet = savedSession;
    } else {
        removeFromStorage('fisher-wallet-session');
    }
}

// Подключение кошелька
async function connectWallet(walletId) {
    const wallet = SUPPORTED_WALLETS.find(w => w.id === walletId);
    if (!wallet) return;
    
    // Показываем статус подключения
    updateConnectionStatus('connecting', wallet.name);
    
    try {
        // Если есть MetaMask и выбран MetaMask, используем прямой доступ
        if (walletId === 'metamask' && window.ethereum) {
            await connectMetaMask();
            return;
        }
        
        // Для мобильных кошельков с deep link
        if (wallet.deepLink && isMobile()) {
            window.location.href = wallet.deepLink;
            return;
        }
        
        // Открываем WalletConnect модалку
        if (walletConnectModal) {
            await walletConnectModal.openModal({
                route: 'SelectWallet'
            });
        }
        
        // В реальном приложении здесь была бы логика WalletConnect
        // Для демо симулируем подключение
        setTimeout(() => simulateWalletConnection(wallet), 1500);
        
    } catch (error) {
        console.error('Connection error:', error);
        showNotification('Failed to connect wallet', 'error');
        updateConnectionStatus('disconnected');
    }
}

// Подключение MetaMask напрямую
async function connectMetaMask() {
    try {
        const accounts = await window.ethereum.request({ method: 'eth_requestAccounts' });
        const chainId = await window.ethereum.request({ method: 'eth_chainId' });
        
        // Проверяем, подключена ли сеть Fisher
        if (chainId !== FISHER_NETWORK.chainId) {
            try {
                await window.ethereum.request({
                    method: 'wallet_addEthereumChain',
                    params: [FISHER_NETWORK]
                });
            } catch (addError) {
                console.log('Network already added or user rejected');
            }
        }
        
        // Получаем баланс через API
        const balanceResult = await api.getBalance(accounts[0]);
        const balance = balanceResult.success ? balanceResult.data.balance || 0 : 0;
        
        const session = {
            connected: true,
            walletId: 'metamask',
            walletName: 'MetaMask',
            walletIcon: '/images/wallets/metamask.svg',
            address: accounts[0],
            balance: balance,
            chainId: 666,
            expiresAt: Date.now() + 24 * 60 * 60 * 1000 // 24 часа
        };
        
        saveSession(session);
        updateWalletUI(session);
        window.currentWallet = session;
        showNotification('✅ MetaMask connected', 'success');
        
    } catch (error) {
        console.error('MetaMask connection error:', error);
        showNotification('Failed to connect MetaMask', 'error');
    }
}

// Симуляция подключения кошелька (для демо)
function simulateWalletConnection(wallet) {
    // Генерируем случайный адрес
    const addresses = [
        '0x742d35Cc6634C0532925a3b844Bc454e4438f44e',
        '0x1F51415288f00e50161882A7702D8511208B3Dd8',
        '0x1234567890123456789012345678901234567890',
        '0xabcdef1234567890abcdef1234567890abcdef12'
    ];
    const randomAddress = addresses[Math.floor(Math.random() * addresses.length)];
    
    // Случайный баланс
    const balance = (Math.random() * 10000 + 100).toFixed(2);
    
    const session = {
        connected: true,
        walletId: wallet.id,
        walletName: wallet.name,
        walletIcon: wallet.icon,
        address: randomAddress,
        balance: parseFloat(balance),
        chainId: 666,
        expiresAt: Date.now() + 24 * 60 * 60 * 1000
    };
    
    saveSession(session);
    updateWalletUI(session);
    window.currentWallet = session;
    closeReownModal();
    showNotification(`✅ Connected to ${wallet.name}`, 'success');
}

// Сохранение сессии
function saveSession(session) {
    saveToStorage('fisher-wallet-session', session);
}

// Обновление UI после подключения
function updateWalletUI(session) {
    const connectBtn = document.getElementById('connectWalletBtn');
    const walletConnected = document.getElementById('walletConnected');
    const walletStatus = document.getElementById('walletStatus');
    
    if (connectBtn) connectBtn.style.display = 'none';
    if (walletConnected) {
        walletConnected.style.display = 'flex';
        document.getElementById('walletIcon').src = session.walletIcon;
        document.getElementById('walletAddress').textContent = formatAddress(session.address);
        document.getElementById('walletBalance').textContent = `${formatNumber(session.balance)} FISHER`;
    }
    
    if (walletStatus) {
        walletStatus.textContent = `${session.walletName}: ${formatAddress(session.address)}`;
    }
    
    // Сохраняем в глобальной переменной
    window.currentWallet = session;
    
    // Обновляем баланс
    refreshBalance();
}

// Отключение кошелька
function disconnectWallet() {
    removeFromStorage('fisher-wallet-session');
    
    const connectBtn = document.getElementById('connectWalletBtn');
    const walletConnected = document.getElementById('walletConnected');
    const walletStatus = document.getElementById('walletStatus');
    
    if (connectBtn) connectBtn.style.display = 'flex';
    if (walletConnected) walletConnected.style.display = 'none';
    if (walletStatus) walletStatus.textContent = 'Connect Wallet';
    
    window.currentWallet = null;
    
    showNotification('Wallet disconnected', 'info');
}

// Обновление баланса
async function refreshBalance() {
    if (!window.currentWallet) return;
    
    const result = await api.getBalance(window.currentWallet.address);
    if (result.success && result.data.balance !== undefined) {
        window.currentWallet.balance = result.data.balance;
        const balanceElement = document.getElementById('walletBalance');
        if (balanceElement) {
            balanceElement.textContent = `${formatNumber(result.data.balance)} FISHER`;
        }
    }
}

// Открытие модального окна Reown
function openReownModal() {
    document.getElementById('reownModal').style.display = 'flex';
}

// Закрытие модального окна
function closeReownModal() {
    document.getElementById('reownModal').style.display = 'none';
}

// Добавление сети Fisher в кошелек
async function addFisherNetwork() {
    if (!window.ethereum) {
        showNotification('Please install MetaMask or another Web3 wallet', 'error');
        return;
    }
    
    try {
        await window.ethereum.request({
            method: 'wallet_addEthereumChain',
            params: [FISHER_NETWORK]
        });
        showNotification('✅ Fisher Network added to wallet!', 'success');
    } catch (error) {
        console.error('Error adding network:', error);
        showNotification('Failed to add network', 'error');
    }
}

// Инициализация при загрузке
document.addEventListener('DOMContentLoaded', initReown);

// Глобальные функции
window.connectWallet = connectWallet;
window.disconnectWallet = disconnectWallet;
window.openReownModal = openReownModal;
window.closeReownModal = closeReownModal;
window.addFisherNetwork = addFisherNetwork;
