import hashlib
import json
import time
from dataclasses import dataclass, asdict
from typing import Optional, Dict, Any
from enum import Enum
import base58
import ecdsa
import binascii

class TxStatus(Enum):
    PENDING = "pending"
    CONFIRMED = "confirmed"
    FAILED = "failed"
    BROADCAST = "broadcast"

class TxType(Enum):
    TRANSFER = "transfer"
    SWAP = "swap"
    BRIDGE = "bridge"
    MINT = "mint"
    STAKE = "stake"
    UNSTAKE = "unstake"
    GOVERNANCE = "governance"

@dataclass
class Transaction:
    """Реальная транзакция блокчейна"""
    sender: str
    recipient: str
    amount: int  # в ufisher (1 FISHER = 1,000,000 ufisher)
    timestamp: int
    fee: int = 0
    tx_type: TxType = TxType.TRANSFER
    signature: Optional[str] = None
    tx_hash: Optional[str] = None
    status: TxStatus = TxStatus.PENDING
    block_height: int = 0
    nonce: int = 0
    chain: str = "fisher"
    data: Optional[Dict] = None
    gas: int = 100000
    gas_price: int = 1  # 1 ufisher per gas
    
    def __post_init__(self):
        if self.tx_hash is None:
            self.tx_hash = self.calculate_hash()
        # Комиссия 10% от суммы
        if self.fee == 0 and self.tx_type != TxType.MINT:
            self.fee = int(self.amount * 0.1)
        if isinstance(self.tx_type, str):
            self.tx_type = TxType(self.tx_type)
        if isinstance(self.status, str):
            self.status = TxStatus(self.status)
    
    def calculate_hash(self) -> str:
        """Вычисляет реальный хеш транзакции"""
        tx_data = {
            'sender': self.sender,
            'recipient': self.recipient,
            'amount': self.amount,
            'fee': self.fee,
            'timestamp': self.timestamp,
            'tx_type': self.tx_type.value,
            'nonce': self.nonce,
            'chain': self.chain,
            'gas': self.gas,
            'gas_price': self.gas_price
        }
        tx_string = json.dumps(tx_data, sort_keys=True)
        return hashlib.sha256(tx_string.encode()).hexdigest()
    
    def sign(self, private_key: str) -> str:
        """Подписывает транзакцию приватным ключом"""
        # Реальная подпись ECDSA secp256k1
        sk = ecdsa.SigningKey.from_string(
            binascii.unhexlify(private_key), 
            curve=ecdsa.SECP256k1
        )
        signature = sk.sign(self.tx_hash.encode())
        self.signature = binascii.hexlify(signature).decode()
        return self.signature
    
    def verify(self) -> bool:
        """Проверяет подпись транзакции"""
        if not self.signature:
            return False
        
        try:
            # Получаем публичный ключ из адреса
            vk = ecdsa.VerifyingKey.from_string(
                binascii.unhexlify(self.sender),
                curve=ecdsa.SECP256k1
            )
            return vk.verify(
                binascii.unhexlify(self.signature),
                self.tx_hash.encode()
            )
        except:
            return False
    
    def get_net_amount(self) -> int:
        """Сумма после вычета комиссии"""
        return self.amount - self.fee
    
    def get_total_gas(self) -> int:
        """Общая стоимость газа"""
        return self.gas * self.gas_price
    
    def to_dict(self) -> dict:
        """Преобразует в словарь"""
        data = asdict(self)
        data['tx_type'] = self.tx_type.value
        data['status'] = self.status.value
        return data
    
    @classmethod
    def from_dict(cls, data: dict) -> 'Transaction':
        """Создает из словаря"""
        if 'tx_type' in data:
            data['tx_type'] = TxType(data['tx_type'])
        if 'status' in data:
            data['status'] = TxStatus(data['status'])
        return cls(**data)
    
    def to_json(self) -> str:
        """Сериализует в JSON"""
        return json.dumps(self.to_dict())
    
    @classmethod
    def from_json(cls, json_str: str) -> 'Transaction':
        """Десериализует из JSON"""
        return cls.from_dict(json.loads(json_str))
    
    def __str__(self) -> str:
        return f"Tx({self.tx_hash[:8]}): {self.sender[:8]} -> {self.recipient[:8]}: {self.amount/1e6:.2f} FISHER"


def new_coinbase_tx(recipient: str, amount: int, data: str = "") -> Transaction:
    """Создает coinbase транзакцию (награда майнеру)"""
    return Transaction(
        sender="system",
        recipient=recipient,
        amount=amount,
        timestamp=int(time.time()),
        fee=0,
        tx_type=TxType.MINT,
        status=TxStatus.CONFIRMED,
        data={"message": data}
    )
