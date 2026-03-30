"""
Fisher Protocol - Block Core
Реализация структуры блока и Proof of Work
"""

import hashlib
import json
import time
from typing import List, Optional
from dataclasses import dataclass, asdict
from .transaction import Transaction

@dataclass
class Block:
    """Структура блока блокчейна"""
    index: int
    timestamp: float
    transactions: List[Transaction]
    previous_hash: str
    hash: str
    nonce: int = 0
    difficulty: int = 4
    miner: str = ""
    reward: float = 0.0
    total_fees: float = 0.0
    size: int = 0
    version: int = 1
    
    def calculate_hash(self) -> str:
        """Вычисляет хеш блока"""
        block_data = {
            'index': self.index,
            'timestamp': self.timestamp,
            'transactions': [tx.to_dict() for tx in self.transactions],
            'previous_hash': self.previous_hash,
            'nonce': self.nonce,
            'miner': self.miner,
            'reward': self.reward,
            'version': self.version
        }
        block_string = json.dumps(block_data, sort_keys=True)
        return hashlib.sha256(block_string.encode()).hexdigest()
    
    def mine_block(self) -> None:
        """Майнинг блока с Proof of Work"""
        target = '0' * self.difficulty
        start_time = time.time()
        
        while self.hash[:self.difficulty] != target:
            self.nonce += 1
            self.hash = self.calculate_hash()
            
            # Прогресс каждые 10000 попыток
            if self.nonce % 10000 == 0:
                elapsed = time.time() - start_time
                hashrate = self.nonce / elapsed if elapsed > 0 else 0
                print(f"  Mining block {self.index}: nonce={self.nonce}, hashrate={hashrate:.0f} H/s")
        
        elapsed = time.time() - start_time
        print(f"  ✅ Block {self.index} mined in {elapsed:.2f}s, nonce={self.nonce}")
    
    def validate(self) -> bool:
        """Проверка валидности блока"""
        if self.hash != self.calculate_hash():
            return False
        
        target = '0' * self.difficulty
        if self.hash[:self.difficulty] != target:
            return False
        
        return True
    
    def to_dict(self) -> dict:
        """Преобразует блок в словарь"""
        data = asdict(self)
        data['transactions'] = [tx.to_dict() for tx in self.transactions]
        return data
    
    @classmethod
    def from_dict(cls, data: dict) -> 'Block':
        """Создает блок из словаря"""
        from .transaction import Transaction
        transactions = [Transaction.from_dict(tx) for tx in data['transactions']]
        block_data = {k: v for k, v in data.items() if k != 'transactions'}
        block = cls(**block_data)
        block.transactions = transactions
        return block
