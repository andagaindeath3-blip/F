// ======================================================
// WALLET CONNECTOR - ОБРАБОТКА ПОДКЛЮЧЕНИЯ КОШЕЛЬКОВ
// ======================================================

// Глобальная переменная для текущего кошелька
window.currentWallet = null;

// Подключение кошелька (вызывается из UI)
window.connectWallet = function(walletId) {
    if (!walletId) {
        openReownModal();
        return;
    }
    connectWallet(walletId);
};

// Отключение кошелька
window.disconnectWallet = function() {
    disconnectWallet();
};

// Получение баланса пользователя
async function getUserBalance(address) {
    const result = await api.getBalance(address);
    return result.success ? result.data.balance || 0 : 0;
}

// Обновление баланса
async function refreshBalance() {
    if (!window.currentWallet) return;
    
    const balance = await getUserBalance(window.currentWallet.address);
    window.currentWallet.balance = balance;
    
    const balanceElement = document.getElementById('walletBalance');
    if (balanceElement) {
        balanceElement.textContent = `${formatNumber(balance)} FISHER`;
    }
    
    return balance;
}

// Отправка транзакции
async function sendTransaction(to, amount) {
    if (!window.currentWallet) {
        showNotification('Please connect wallet first', 'error');
        return null;
    }
    
    try {
        // Для MetaMask используем прямой вызов
        if (window.currentWallet.walletId === 'metamask' && window.ethereum) {
            const transactionParameters = {
                to: to,
                from: window.currentWallet.address,
                value: Web3.utils.toHex(Web3.utils.toWei(amount.toString(), 'ether')),
                chainId: FISHER_NETWORK.chainId
            };
            
            const txHash = await window.ethereum.request({
                method: 'eth_sendTransaction',
                params: [transactionParameters]
            });
            
            showNotification(`Transaction sent: ${txHash.substring(0, 10)}...`, 'success');
            return txHash;
        }
        
        // Для WalletConnect и других кошельков - через API
        const result = await api.sendTransaction(window.currentWallet.address, to, amount);
        
        if (result.success) {
            showNotification('Transaction sent successfully', 'success');
            refreshBalance();
            return result.data.hash;
        } else {
            showNotification(result.error || 'Transaction failed', 'error');
            return null;
        }
        
    } catch (error) {
        console.error('Transaction error:', error);
        showNotification('Transaction failed: ' + error.message, 'error');
        return null;
    }
}

// Подпись сообщения
async function signMessage(message) {
    if (!window.currentWallet) {
        showNotification('Please connect wallet first', 'error');
        return null;
    }
    
    try {
        if (window.currentWallet.walletId === 'metamask' && window.ethereum) {
            const signature = await window.ethereum.request({
                method: 'personal_sign',
                params: [message, window.currentWallet.address]
            });
            return signature;
        }
        
        showNotification('Signing not supported for this wallet', 'error');
        return null;
        
    } catch (error) {
        console.error('Signing error:', error);
        showNotification('Failed to sign message', 'error');
        return null;
    }
}

// Переключение сети
async function switchNetwork(chainId) {
    if (!window.ethereum) {
        showNotification('No web3 provider', 'error');
        return false;
    }
    
    try {
        await window.ethereum.request({
            method: 'wallet_switchEthereumChain',
            params: [{ chainId: chainId }]
        });
        return true;
    } catch (error) {
        if (error.code === 4902) {
            // Сеть не добавлена, пробуем добавить
            return await addFisherNetwork();
        }
        console.error('Error switching network:', error);
        return false;
    }
}

// Экспорт
window.getUserBalance = getUserBalance;
window.refreshBalance = refreshBalance;
window.sendTransaction = sendTransaction;
window.signMessage = signMessage;
window.switchNetwork = switchNetwork;
