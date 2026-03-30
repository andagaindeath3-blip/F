// ======================================================
// FISHER PROTOCOL - UTILITIES
// ======================================================

// Константы
const FISHER_CONFIG = {
    CHAIN_ID: "FISHER",
    CHAIN_NAME: "Fisher Protocol",
    CHAIN_ID_DECIMAL: 666,
    FISHER_PRICE: 666,
    FEE_PERCENT: 10,
    OWNER_EVM: "0x1F51415288f00e50161882A7702D8511208B3Dd8",
    OWNER_BTC: "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef",
    API_URL: window.location.origin,
    BLOCK_TIME: 6000, // ms
    NATIVE_DECIMALS: 18,
    FREE_MINT_AMOUNT: 100,
    STAKING_APR: 0.13,
    MINING_REWARD: 1000,
};

// Форматирование адреса
function formatAddress(address) {
    if (!address) return '';
    if (address.length <= 12) return address;
    return address.substring(0, 6) + '...' + address.substring(address.length - 4);
}

// Форматирование числа
function formatNumber(num, decimals = 2) {
    if (num === undefined || num === null) return '0';
    return Number(num).toFixed(decimals);
}

// Форматирование валюты
function formatCurrency(amount, currency = 'USD') {
    if (amount === undefined || amount === null) return '$0';
    return new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency: currency,
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
    }).format(amount);
}

// Форматирование даты
function formatDate(timestamp) {
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now - date;
    const diffSec = Math.floor(diffMs / 1000);
    const diffMin = Math.floor(diffSec / 60);
    const diffHour = Math.floor(diffMin / 60);
    const diffDay = Math.floor(diffHour / 24);

    if (diffSec < 60) return `${diffSec} sec ago`;
    if (diffMin < 60) return `${diffMin} min ago`;
    if (diffHour < 24) return `${diffHour} hour ago`;
    if (diffDay < 7) return `${diffDay} day ago`;
    
    return date.toLocaleDateString();
}

// Копирование в буфер обмена
async function copyToClipboard(text) {
    try {
        await navigator.clipboard.writeText(text);
        showNotification('✅ Copied to clipboard!', 'success');
        return true;
    } catch (err) {
        showNotification('❌ Failed to copy', 'error');
        return false;
    }
}

// Показать уведомление
function showNotification(message, type = 'info', duration = 3000) {
    const notification = document.createElement('div');
    notification.className = `notification notification-${type}`;
    notification.textContent = message;
    
    Object.assign(notification.style, {
        position: 'fixed',
        top: '20px',
        right: '20px',
        padding: '1rem 2rem',
        background: type === 'success' ? '#10b981' : type === 'error' ? '#ef4444' : '#6366f1',
        color: 'white',
        borderRadius: '12px',
        zIndex: '9999',
        animation: 'slideIn 0.3s ease',
        boxShadow: '0 10px 30px rgba(0,0,0,0.3)'
    });
    
    document.body.appendChild(notification);
    
    setTimeout(() => {
        notification.style.animation = 'slideOut 0.3s ease';
        setTimeout(() => notification.remove(), 300);
    }, duration);
}

// Получение параметров из URL
function getUrlParams() {
    const params = new URLSearchParams(window.location.search);
    const result = {};
    for (const [key, value] of params) {
        result[key] = value;
    }
    return result;
}

// Валидация адреса
function isValidAddress(address) {
    return address && /^0x[a-fA-F0-9]{40}$/.test(address);
}

// Валидация суммы
function isValidAmount(amount, min = 0, max = Infinity) {
    const num = parseFloat(amount);
    return !isNaN(num) && num > min && num <= max;
}

// Задержка
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

// Дебаунс
function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

// Троттлинг
function throttle(func, limit) {
    let inThrottle;
    return function(...args) {
        if (!inThrottle) {
            func.apply(this, args);
            inThrottle = true;
            setTimeout(() => inThrottle = false, limit);
        }
    };
}

// Генерация ID
function generateId(prefix = '') {
    return prefix + Date.now() + '-' + Math.random().toString(36).substr(2, 9);
}

// Сохранение в localStorage
function saveToStorage(key, value) {
    try {
        localStorage.setItem(key, JSON.stringify(value));
        return true;
    } catch (e) {
        console.error('Error saving to storage:', e);
        return false;
    }
}

// Загрузка из localStorage
function loadFromStorage(key, defaultValue = null) {
    try {
        const value = localStorage.getItem(key);
        return value ? JSON.parse(value) : defaultValue;
    } catch (e) {
        console.error('Error loading from storage:', e);
        return defaultValue;
    }
}

// Удаление из localStorage
function removeFromStorage(key) {
    try {
        localStorage.removeItem(key);
        return true;
    } catch (e) {
        console.error('Error removing from storage:', e);
        return false;
    }
}

// Очистка localStorage
function clearStorage() {
    try {
        localStorage.clear();
        return true;
    } catch (e) {
        console.error('Error clearing storage:', e);
        return false;
    }
}

// Получение текущей даты и времени
function getCurrentDateTime() {
    const now = new Date();
    return {
        date: now.toLocaleDateString(),
        time: now.toLocaleTimeString(),
        timestamp: now.getTime(),
        iso: now.toISOString()
    };
}

// Конвертация wei в ether
function fromWei(wei, decimals = 18) {
    return parseFloat(wei) / Math.pow(10, decimals);
}

// Конвертация ether в wei
function toWei(ether, decimals = 18) {
    return Math.floor(parseFloat(ether) * Math.pow(10, decimals));
}

// Округление до определенного количества знаков
function roundTo(num, decimals = 2) {
    return Math.round(num * Math.pow(10, decimals)) / Math.pow(10, decimals);
}

// Проверка на мобильное устройство
function isMobile() {
    return /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent);
}

// Получение цвета по типу
function getColorByType(type) {
    const colors = {
        'success': '#10b981',
        'error': '#ef4444',
        'warning': '#f59e0b',
        'info': '#6366f1',
        'primary': '#6366f1',
        'secondary': '#9ca3af',
        'accent': '#f59e0b'
    };
    return colors[type] || colors.info;
}

// Экспорт в CSV
function exportToCSV(data, filename = 'export.csv') {
    if (!data || !data.length) return;
    
    const headers = Object.keys(data[0]);
    const csv = [
        headers.join(','),
        ...data.map(row => headers.map(h => JSON.stringify(row[h] || '')).join(','))
    ].join('\n');
    
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    window.URL.revokeObjectURL(url);
}

// Глобальные функции
window.formatAddress = formatAddress;
window.formatNumber = formatNumber;
window.formatCurrency = formatCurrency;
window.formatDate = formatDate;
window.copyToClipboard = copyToClipboard;
window.showNotification = showNotification;
window.isValidAddress = isValidAddress;
window.isValidAmount = isValidAmount;
