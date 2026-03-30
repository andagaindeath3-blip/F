"""
Fisher Protocol - Wallet Core
Управление кошельками, ключами и адресами
"""

import hashlib
import secrets
import ecdsa
import binascii
import base58
from typing import Tuple, Optional
from .transaction import Transaction

class Wallet:
    """Криптовалютный кошелек"""
    
    def __init__(self, private_key: Optional[str] = None):
        self.private_key = private_key or self._generate_private_key()
        self.public_key = self._derive_public_key()
        self.address = self._derive_address()
        self.balance = 0.0
        self.nonce = 0
    
    def _generate_private_key(self) -> str:
        """Генерирует новый приватный ключ"""
        return secrets.token_hex(32)
    
    def _derive_public_key(self) -> str:
        """Выводит публичный ключ из приватного"""
        sk = ecdsa.SigningKey.from_string(
            binascii.unhexlify(self.private_key),
            curve=ecdsa.SECP256k1
        )
        vk = sk.get_verifying_key()
        return binascii.hexlify(vk.to_string()).decode()
    
    def _derive_address(self) -> str:
        """Выводит адрес из публичного ключа"""
        # SHA-256 хеш
        sha256_hash = hashlib.sha256(binascii.unhexlify(self.public_key)).digest()
        
        # RIPEMD-160 хеш
        import hashlib
        ripemd160 = hashlib.new('ripemd160')
        ripemd160.update(sha256_hash)
        pubkey_hash = ripemd160.digest()
        
        # Добавляем версию (0x00 для mainnet)
        versioned = b'\x00' + pubkey_hash
        
        # Контрольная сумма
        checksum = hashlib.sha256(hashlib.sha256(versioned).digest()).digest()[:4]
        
        # Полный адрес
        address_bytes = versioned + checksum
        
        # Base58 кодирование
        address = base58.b58encode(address_bytes).decode()
        
        return address
    
    def sign_transaction(self, tx: Transaction) -> str:
        """Подписывает транзакцию"""
        return tx.sign(self.private_key)
    
    def create_transaction(self, recipient: str, amount: float) -> Transaction:
        """Создает новую транзакцию"""
        tx = Transaction(
            sender=self.address,
            recipient=recipient,
            amount=amount,
            timestamp=int(time.time()),
            nonce=self.nonce
        )
        self.nonce += 1
        return tx
    
    def to_dict(self) -> dict:
        """Преобразует кошелек в словарь"""
        return {
            'address': self.address,
            'balance': self.balance,
            'nonce': self.nonce
        }
    
    @classmethod
    def from_private_key(cls, private_key: str) -> 'Wallet':
        """Создает кошелек из приватного ключа"""
        return cls(private_key)


def create_wallet() -> Tuple[Wallet, str, str]:
    """Создает новый кошелек"""
    wallet = Wallet()
    return wallet, wallet.private_key, wallet.address
