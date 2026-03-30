import hashlib
import json
import time
from typing import List, Dict, Optional, Tuple
from dataclasses import dataclass, asdict
import threading
import pickle
import os
from transaction import Transaction, TxStatus, TxType, new_coinbase_tx
from mempool import Mempool

@dataclass
class Block:
    """Реальный блок блокчейна"""
    index: int
    timestamp: int
    transactions: List[Transaction]
    previous_hash: str
    hash: str
    nonce: int = 0
    difficulty: int = 4
    miner: str = ""
    reward: int = 0
    total_fees: int = 0
    size: int = 0
    version: int = 1
    
    def calculate_hash(self) -> str:
        """Вычисляет хеш блока"""
        block_data = {
            'index': self.index,
            'timestamp': self.timestamp,
            'transactions': [tx.tx_hash for tx in self.transactions],
            'previous_hash': self.previous_hash,
            'nonce': self.nonce,
            'miner': self.miner,
            'reward': self.reward,
            'version': self.version
        }
        block_string = json.dumps(block_data, sort_keys=True)
        return hashlib.sha256(block_string.encode()).hexdigest()
    
    def mine(self) -> None:
        """Реальный майнинг с Proof of Work"""
        target = '0' * self.difficulty
        start_time = time.time()
        
        while self.hash[:self.difficulty] != target:
            self.nonce += 1
            self.hash = self.calculate_hash()
            
            # Каждые 10000 попыток выводим прогресс
            if self.nonce % 10000 == 0:
                elapsed = time.time() - start_time
                print(f"  Mining block {self.index}: nonce={self.nonce}, hashrate={self.nonce/elapsed:.0f} H/s")
        
        elapsed = time.time() - start_time
        print(f"  ✅ Block {self.index} mined in {elapsed:.2f}s, nonce={self.nonce}")
    
    def validate(self) -> bool:
        """Проверка валидности блока"""
        # Проверяем хеш
        if self.hash != self.calculate_hash():
            return False
        
        # Проверяем сложность
        target = '0' * self.difficulty
        if self.hash[:self.difficulty] != target:
            return False
        
        return True
    
    def to_dict(self) -> dict:
        """Преобразует в словарь"""
        data = asdict(self)
        data['transactions'] = [tx.to_dict() for tx in self.transactions]
        return data
    
    @classmethod
    def from_dict(cls, data: dict) -> 'Block':
        """Создает из словаря"""
        transactions = [Transaction.from_dict(tx) for tx in data['transactions']]
        block_data = {k: v for k, v in data.items() if k != 'transactions'}
        block = cls(**block_data)
        block.transactions = transactions
        return block


class Blockchain:
    """Реальный блокчейн с UTXO и балансами"""
    
    def __init__(self, data_dir: str = "./data"):
        self.chain: List[Block] = []
        self.mempool = Mempool()
        self.difficulty = 4
        self.mining_reward = 1_000_000  # 1 FISHER в ufisher
        self.owner_address = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
        self.owner_btc = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
        self.fee_percent = 10
        self.fisher_price = 666  # в USD
        self.balances: Dict[str, int] = {}  # балансы в ufisher
        self._lock = threading.RLock()
        self.processing = False
        self.total_supply = 10_000_000_000_000  # 10 млн FISHER в ufisher
        self.data_dir = data_dir
        
        # Создаем директорию для данных
        os.makedirs(data_dir, exist_ok=True)
        
        # Загружаем или создаем блокчейн
        self._load_or_create()
        
        # Подписываемся на новые транзакции
        self.mempool.on_transaction(self._on_new_transaction)
    
    def _load_or_create(self):
        """Загружает блокчейн из файла или создает новый"""
        chain_file = os.path.join(self.data_dir, "chain.dat")
        
        if os.path.exists(chain_file):
            try:
                with open(chain_file, 'rb') as f:
                    data = pickle.load(f)
                    self.chain = data['chain']
                    self.balances = data['balances']
                    self.total_supply = data['total_supply']
                    print(f"✅ Loaded blockchain from {chain_file}: {len(self.chain)} blocks")
            except Exception as e:
                print(f"⚠️ Failed to load blockchain: {e}")
                self._create_genesis_block()
        else:
            self._create_genesis_block()
    
    def _save(self):
        """Сохраняет блокчейн в файл"""
        chain_file = os.path.join(self.data_dir, "chain.dat")
        try:
            with open(chain_file, 'wb') as f:
                pickle.dump({
                    'chain': self.chain,
                    'balances': self.balances,
                    'total_supply': self.total_supply
                }, f)
        except Exception as e:
            print(f"⚠️ Failed to save blockchain: {e}")
    
    def _create_genesis_block(self) -> None:
        """Создает генезис блок"""
        # Создаем coinbase транзакцию
        coinbase_tx = new_coinbase_tx(
            recipient=self.owner_address,
            amount=self.total_supply,
            data="Fisher Protocol Genesis Block - Mainnet Launch"
        )
        
        genesis_block = Block(
            index=0,
            timestamp=int(time.time()),
            transactions=[coinbase_tx],
            previous_hash="0" * 64,
            hash="",
            difficulty=self.difficulty,
            miner=self.owner_address,
            reward=self.total_supply,
            total_fees=0
        )
        genesis_block.hash = genesis_block.calculate_hash()
        self.chain.append(genesis_block)
        
        # Устанавливаем баланс
        self.balances[self.owner_address] = self.total_supply
        
        # Сохраняем
        self._save()
        
        print(f"✅ Genesis block created: {genesis_block.hash[:16]}...")
        print(f"💰 {self.total_supply/1e6:,.0f} FISHER minted to {self.owner_address}")
    
    def _on_new_transaction(self, event: str, data: dict):
        """Обработчик новых транзакций"""
        if event == 'new_transaction':
            self._try_instant_processing()
    
    def _try_instant_processing(self):
        """Попытка моментальной обработки транзакций"""
        with self._lock:
            if self.processing:
                return
            
            if self.mempool.get_pending_count() >= 5:  # При 5+ транзакциях
                self.processing = True
                try:
                    block = self._create_block()
                    if block:
                        self._save()
                finally:
                    self.processing = False
    
    def process_transaction_instant(self, tx: Transaction) -> Tuple[bool, str]:
        """Моментальная обработка транзакции"""
        with self._lock:
            # Проверка баланса
            sender_balance = self.get_balance(tx.sender)
            total_cost = tx.amount + tx.get_total_gas()
            
            if sender_balance < total_cost:
                tx.status = TxStatus.FAILED
                return False, f"Insufficient balance: {sender_balance/1e6:.2f} < {total_cost/1e6:.2f} FISHER"
            
            # Добавляем в мемпул
            success = self.mempool.add_transaction(tx)
            
            if success:
                # Моментально списываем баланс (резервируем)
                self.balances[tx.sender] = self.balances.get(tx.sender, 0) - total_cost
                return True, tx.tx_hash
            else:
                return False, "Failed to add to mempool"
    
    def _create_block(self) -> Optional[Block]:
        """Создает новый блок"""
        with self._lock:
            # Получаем транзакции из мемпула
            transactions = self.mempool.get_transactions_for_block(100)
            if not transactions:
                return None
            
            # Создаем coinbase транзакцию (награда майнеру)
            coinbase_tx = new_coinbase_tx(
                recipient=self.owner_address,
                amount=self.mining_reward,
                data=f"Block {len(self.chain)} reward"
            )
            
            all_txs = [coinbase_tx] + transactions
            
            # Считаем общие комиссии
            total_fees = sum(tx.fee for tx in transactions)
            
            # Создаем блок
            new_block = Block(
                index=len(self.chain),
                timestamp=int(time.time()),
                transactions=all_txs,
                previous_hash=self.chain[-1].hash,
                hash="",
                difficulty=self.difficulty,
                miner=self.owner_address,
                reward=self.mining_reward,
                total_fees=total_fees
            )
            
            # Майним блок
            print(f"⛏️ Mining block #{new_block.index}...")
            new_block.mine()
            
            # Добавляем в цепочку
            self.chain.append(new_block)
            
            # Подтверждаем транзакции
            for tx in transactions:
                tx.status = TxStatus.CONFIRMED
                tx.block_height = new_block.index
                
                # Зачисляем получателю
                net_amount = tx.get_net_amount()
                self.balances[tx.recipient] = self.balances.get(tx.recipient, 0) + net_amount
                
                # Комиссия владельцу
                self.balances[self.owner_address] = self.balances.get(self.owner_address, 0) + tx.fee
                
                # Удаляем из мемпула
                self.mempool.remove_transaction(tx.tx_hash)
            
            # Награда майнеру
            self.balances[self.owner_address] = self.balances.get(self.owner_address, 0) + self.mining_reward
            self.total_supply += self.mining_reward
            
            print(f"✅ Block #{new_block.index} created with {len(transactions)} transactions, fees: {total_fees/1e6:.2f} FISHER")
            
            return new_block
    
    def get_balance(self, address: str) -> int:
        """Получает баланс адреса в ufisher"""
        with self._lock:
            # Баланс из подтвержденных транзакций
            confirmed_balance = self.balances.get(address, 0)
            
            # Учитываем ожидающие транзакции (отправитель)
            pending_out = 0
            for mempool_tx in self.mempool.pending.values():
                tx = mempool_tx.tx
                if tx.sender == address:
                    pending_out += tx.amount + tx.get_total_gas()
            
            return confirmed_balance - pending_out
    
    def get_transaction_status(self, tx_hash: str) -> Optional[dict]:
        """Получает статус транзакции"""
        # Проверяем в мемпуле
        tx = self.mempool.get_transaction(tx_hash)
        if tx:
            return {
                'status': tx.status.value,
                'tx_hash': tx.tx_hash,
                'type': tx.tx_type.value,
                'amount': tx.amount / 1e6,
                'fee': tx.fee / 1e6,
                'block': None,
                'confirmations': 0
            }
        
        # Проверяем в цепочке
        for block in self.chain:
            for tx in block.transactions:
                if tx.tx_hash == tx_hash:
                    confirmations = len(self.chain) - block.index - 1
                    return {
                        'status': tx.status.value,
                        'tx_hash': tx.tx_hash,
                        'type': tx.tx_type.value,
                        'amount': tx.amount / 1e6,
                        'fee': tx.fee / 1e6,
                        'block': block.index,
                        'timestamp': block.timestamp,
                        'block_hash': block.hash[:16],
                        'confirmations': confirmations
                    }
        
        return None
    
    def get_transaction_history(self, address: str, limit: int = 50) -> List[dict]:
        """История транзакций адреса"""
        txs = []
        
        # Проверяем в цепочке
        for block in self.chain:
            for tx in block.transactions:
                if tx.sender == address or tx.recipient == address:
                    txs.append({
                        'hash': tx.tx_hash,
                        'type': tx.tx_type.value,
                        'from': tx.sender,
                        'to': tx.recipient,
                        'amount': tx.amount / 1e6,
                        'fee': tx.fee / 1e6,
                        'status': tx.status.value,
                        'block': block.index,
                        'timestamp': block.timestamp,
                        'confirmations': len(self.chain) - block.index - 1
                    })
        
        # Сортируем по времени
        txs.sort(key=lambda x: x['timestamp'], reverse=True)
        
        return txs[:limit]
    
    def get_chain_info(self) -> dict:
        """Информация о блокчейне"""
        with self._lock:
            return {
                'chain_id': 'FISHER',
                'chain_name': 'Fisher Protocol',
                'height': len(self.chain) - 1,
                'blocks': len(self.chain),
                'pending_txs': self.mempool.get_pending_count(),
                'difficulty': self.difficulty,
                'price': self.fisher_price,
                'fee_percent': self.fee_percent,
                'owner_address': self.owner_address,
                'owner_btc': self.owner_btc,
                'total_supply': self.total_supply / 1e6,
                'version': '3.0.0',
                'last_block_time': self.chain[-1].timestamp if self.chain else 0,
                'last_block_hash': self.chain[-1].hash[:16] if self.chain else None
            }
    
    def get_last_blocks(self, count: int = 10) -> List[dict]:
        """Последние блоки"""
        with self._lock:
            blocks = []
            for block in self.chain[-count:]:
                blocks.append({
                    'index': block.index,
                    'hash': block.hash,
                    'hash_short': block.hash[:16],
                    'timestamp': block.timestamp,
                    'transactions_count': len(block.transactions),
                    'total_fees': block.total_fees / 1e6,
                    'miner': block.miner,
                    'size': block.size,
                    'difficulty': block.difficulty
                })
            return blocks
    
    def get_mempool_stats(self) -> dict:
        """Статистика мемпула"""
        return self.mempool.get_stats()
    
    def get_holders(self, limit: int = 100) -> List[dict]:
        """Топ держателей"""
        holders = []
        for addr, balance in self.balances.items():
            if balance > 0:
                holders.append({
                    'address': addr,
                    'balance': balance / 1e6,
                    'percentage': (balance / self.total_supply) * 100
                })
        
        holders.sort(key=lambda x: x['balance'], reverse=True)
        return holders[:limit]
    
    def get_utxo(self, address: str) -> List[dict]:
        """Получает UTXO для адреса"""
        utxos = []
        
        for block in self.chain:
            for tx in block.transactions:
                if tx.recipient == address and tx.status == TxStatus.CONFIRMED:
                    utxos.append({
                        'tx_hash': tx.tx_hash,
                        'amount': tx.amount / 1e6,
                        'block': block.index,
                        'confirmations': len(self.chain) - block.index - 1
                    })
        
        return utxos
