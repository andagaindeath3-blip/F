#!/usr/bin/env python3
"""
Fisher Protocol - Complete Multi-Chain Blockchain System
Integrates with all major blockchains: Ethereum, Bitcoin, BSC, Solana, Cosmos, etc.
"""

import tkinter as tk
from tkinter import ttk, scrolledtext, messagebox, filedialog
import threading
import time
import json
import os
import sys
import hashlib
import pickle
import requests
import base58
import binascii
from datetime import datetime
from typing import Optional, List, Dict, Tuple, Any
from dataclasses import dataclass, asdict
from enum import Enum
import queue
import random
import hmac
import struct

# ======================================================
# CONSTANTS - ALL BLOCKCHAINS
# ======================================================

class ChainType(Enum):
    EVM = "evm"           # Ethereum, BSC, Polygon, Arbitrum, etc.
    BITCOIN = "bitcoin"   # Bitcoin, Litecoin, Dogecoin
    SOLANA = "solana"     # Solana
    COSMOS = "cosmos"     # Cosmos, Osmosis, Juno
    TRON = "tron"         # TRON
    POLKADOT = "polkadot" # Polkadot, Kusama
    NEAR = "near"         # NEAR Protocol
    APTOS = "aptos"       # Aptos, Sui
    TON = "ton"           # TON Blockchain
    CARDANO = "cardano"   # Cardano
    AVAX = "avax"         # Avalanche
    FANTOM = "fantom"     # Fantom
    ARBITRUM = "arbitrum" # Arbitrum
    OPTIMISM = "optimism" # Optimism
    BASE = "base"         # Base Chain
    LINEA = "linea"       # Linea
    ZKSYNC = "zksync"     # zkSync Era
    SCROLL = "scroll"     # Scroll

class Network:
    """Network configuration"""
    def __init__(self, name: str, chain_type: ChainType, chain_id: int, rpc_url: str, 
                 native_token: str, explorer: str, bridge_supported: bool = True):
        self.name = name
        self.chain_type = chain_type
        self.chain_id = chain_id
        self.rpc_url = rpc_url
        self.native_token = native_token
        self.explorer = explorer
        self.bridge_supported = bridge_supported
        self.is_active = True

# ======================================================
# ALL NETWORKS CONFIGURATION
# ======================================================

NETWORKS = {
    # EVM Networks
    "ethereum": Network("Ethereum", ChainType.EVM, 1, "https://mainnet.infura.io/v3/", "ETH", "https://etherscan.io"),
    "bsc": Network("BNB Chain", ChainType.EVM, 56, "https://bsc-dataseed.binance.org/", "BNB", "https://bscscan.com"),
    "polygon": Network("Polygon", ChainType.EVM, 137, "https://polygon-rpc.com/", "MATIC", "https://polygonscan.com"),
    "arbitrum": Network("Arbitrum", ChainType.EVM, 42161, "https://arb1.arbitrum.io/rpc", "ETH", "https://arbiscan.io"),
    "optimism": Network("Optimism", ChainType.EVM, 10, "https://mainnet.optimism.io", "ETH", "https://optimistic.etherscan.io"),
    "base": Network("Base", ChainType.EVM, 8453, "https://mainnet.base.org", "ETH", "https://basescan.org"),
    "avalanche": Network("Avalanche", ChainType.EVM, 43114, "https://api.avax.network/ext/bc/C/rpc", "AVAX", "https://snowtrace.io"),
    "fantom": Network("Fantom", ChainType.EVM, 250, "https://rpc.ftm.tools", "FTM", "https://ftmscan.com"),
    "linea": Network("Linea", ChainType.EVM, 59144, "https://rpc.linea.build", "ETH", "https://lineascan.build"),
    "zksync": Network("zkSync Era", ChainType.EVM, 324, "https://mainnet.era.zksync.io", "ETH", "https://explorer.zksync.io"),
    "scroll": Network("Scroll", ChainType.EVM, 534352, "https://rpc.scroll.io", "ETH", "https://scrollscan.com"),
    "celo": Network("Celo", ChainType.EVM, 42220, "https://forno.celo.org", "CELO", "https://celoscan.io"),
    "moonbeam": Network("Moonbeam", ChainType.EVM, 1284, "https://rpc.api.moonbeam.network", "GLMR", "https://moonscan.io"),
    "gnosis": Network("Gnosis", ChainType.EVM, 100, "https://rpc.gnosischain.com", "xDAI", "https://gnosisscan.io"),
    "klaytn": Network("Klaytn", ChainType.EVM, 8217, "https://public-node-api.klaytnapi.com/v1/cypress", "KLAY", "https://scope.klaytn.com"),
    "cronos": Network("Cronos", ChainType.EVM, 25, "https://evm.cronos.org", "CRO", "https://cronoscan.com"),
    "meter": Network("Meter", ChainType.EVM, 82, "https://rpc.meter.io", "MTR", "https://scan.meter.io"),
    "metis": Network("Metis", ChainType.EVM, 1088, "https://andromeda.metis.io/?owner=1088", "METIS", "https://explorer.metis.io"),
    
    # Bitcoin Networks
    "bitcoin": Network("Bitcoin", ChainType.BITCOIN, 0, "https://blockchain.info", "BTC", "https://blockchain.info", True),
    "litecoin": Network("Litecoin", ChainType.BITCOIN, 2, "https://litecoin.space", "LTC", "https://litecoin.space", True),
    "dogecoin": Network("Dogecoin", ChainType.BITCOIN, 3, "https://chain.so", "DOGE", "https://chain.so", True),
    "bitcoin_cash": Network("Bitcoin Cash", ChainType.BITCOIN, 4, "https://blockchair.com", "BCH", "https://blockchair.com", True),
    
    # Solana
    "solana": Network("Solana", ChainType.SOLANA, 101, "https://api.mainnet-beta.solana.com", "SOL", "https://explorer.solana.com", True),
    
    # Cosmos Ecosystem
    "cosmos": Network("Cosmos Hub", ChainType.COSMOS, 1, "https://rpc.cosmos.network", "ATOM", "https://www.mintscan.io/cosmos", True),
    "osmosis": Network("Osmosis", ChainType.COSMOS, 1, "https://rpc.osmosis.zone", "OSMO", "https://www.mintscan.io/osmosis", True),
    "juno": Network("Juno", ChainType.COSMOS, 1, "https://rpc.juno.strange.love", "JUNO", "https://www.mintscan.io/juno", True),
    "secret": Network("Secret Network", ChainType.COSMOS, 1, "https://rpc.secret.zone", "SCRT", "https://www.mintscan.io/secret", True),
    "akash": Network("Akash", ChainType.COSMOS, 1, "https://rpc.akash.network", "AKT", "https://www.mintscan.io/akash", True),
    "evmos": Network("Evmos", ChainType.COSMOS, 9001, "https://evmos.lava.build", "EVMOS", "https://evm.evmos.org", True),
    "kava": Network("Kava", ChainType.COSMOS, 2222, "https://evm.kava.io", "KAVA", "https://kavascan.com", True),
    "injective": Network("Injective", ChainType.COSMOS, 1, "https://sentry.lcd.injective.network", "INJ", "https://explorer.injective.network", True),
    
    # TRON
    "tron": Network("TRON", ChainType.TRON, 1, "https://api.trongrid.io", "TRX", "https://tronscan.org", True),
    
    # Polkadot
    "polkadot": Network("Polkadot", ChainType.POLKADOT, 0, "https://rpc.polkadot.io", "DOT", "https://polkadot.subscan.io", True),
    "kusama": Network("Kusama", ChainType.POLKADOT, 2, "https://kusama-rpc.polkadot.io", "KSM", "https://kusama.subscan.io", True),
    
    # NEAR
    "near": Network("NEAR Protocol", ChainType.NEAR, 1, "https://rpc.mainnet.near.org", "NEAR", "https://explorer.near.org", True),
    
    # Aptos/Sui
    "aptos": Network("Aptos", ChainType.APTOS, 1, "https://fullnode.mainnet.aptoslabs.com", "APT", "https://explorer.aptoslabs.com", True),
    "sui": Network("Sui", ChainType.APTOS, 1, "https://fullnode.mainnet.sui.io", "SUI", "https://suiscan.xyz", True),
    
    # TON
    "ton": Network("TON", ChainType.TON, 1, "https://toncenter.com/api/v2", "TON", "https://tonscan.org", True),
    
    # Cardano
    "cardano": Network("Cardano", ChainType.CARDANO, 1, "https://cardano-mainnet.blockfrost.io", "ADA", "https://cardanoscan.io", True),
    
    # Algorand
    "algorand": Network("Algorand", ChainType.EVM, 1, "https://mainnet-api.algonode.cloud", "ALGO", "https://algoexplorer.io", True),
    
    # Hedera
    "hedera": Network("Hedera", ChainType.EVM, 295, "https://mainnet.hashio.io/api", "HBAR", "https://hashscan.io", True),
}

# ======================================================
# TRANSACTION MODULE
# ======================================================

class TxStatus(Enum):
    PENDING = "pending"
    CONFIRMED = "confirmed"
    FAILED = "failed"
    BRIDGED = "bridged"

class TxType(Enum):
    TRANSFER = "transfer"
    SWAP = "swap"
    BRIDGE = "bridge"
    MINT = "mint"
    STAKE = "stake"
    CROSS_CHAIN = "cross_chain"

@dataclass
class CrossChainTransaction:
    """Cross-chain transaction"""
    tx_hash: str
    source_chain: str
    target_chain: str
    sender: str
    recipient: str
    amount: float
    fee: float
    status: str
    timestamp: float
    bridge_id: str

@dataclass
class Transaction:
    """Multi-chain transaction model"""
    sender: str
    recipient: str
    amount: float
    timestamp: float
    chain: str = "fisher"
    fee: float = 0.0
    tx_type: TxType = TxType.TRANSFER
    tx_hash: str = ""
    status: TxStatus = TxStatus.PENDING
    block_height: int = 0
    target_chain: Optional[str] = None
    bridge_data: Optional[Dict] = None
    
    def __post_init__(self):
        if not self.tx_hash:
            self.tx_hash = self.calculate_hash()
        if self.fee == 0 and self.tx_type != TxType.MINT:
            self.fee = self.amount * 0.1
    
    def calculate_hash(self) -> str:
        """Calculate transaction hash"""
        data = f"{self.sender}{self.recipient}{self.amount}{self.timestamp}{self.chain}"
        return hashlib.sha256(data.encode()).hexdigest()[:16]
    
    def get_net_amount(self) -> float:
        """Get amount after fee"""
        return self.amount - self.fee
    
    def to_dict(self) -> dict:
        return {
            'hash': self.tx_hash,
            'from': self.sender,
            'to': self.recipient,
            'amount': self.amount,
            'fee': self.fee,
            'type': self.tx_type.value,
            'chain': self.chain,
            'status': self.status.value,
            'target_chain': self.target_chain
        }

# ======================================================
# BRIDGE MODULE
# ======================================================

class BridgeManager:
    """Manages cross-chain bridges"""
    
    def __init__(self):
        self.active_bridges: Dict[str, Dict] = {}
        self.pending_bridges: List[CrossChainTransaction] = []
        self.completed_bridges: List[CrossChainTransaction] = []
        
    def bridge_to_chain(self, tx: Transaction, target_chain: str) -> CrossChainTransaction:
        """Bridge transaction to another chain"""
        bridge_id = hashlib.sha256(f"{tx.tx_hash}{target_chain}{time.time()}".encode()).hexdigest()[:16]
        
        bridge_tx = CrossChainTransaction(
            tx_hash=tx.tx_hash,
            source_chain=tx.chain,
            target_chain=target_chain,
            sender=tx.sender,
            recipient=tx.recipient,
            amount=tx.get_net_amount(),
            fee=tx.fee,
            status="pending",
            timestamp=time.time(),
            bridge_id=bridge_id
        )
        
        self.pending_bridges.append(bridge_tx)
        return bridge_tx
    
    def confirm_bridge(self, bridge_id: str) -> bool:
        """Confirm bridge transaction"""
        for tx in self.pending_bridges:
            if tx.bridge_id == bridge_id:
                tx.status = "confirmed"
                self.pending_bridges.remove(tx)
                self.completed_bridges.append(tx)
                return True
        return False
    
    def get_bridge_status(self, bridge_id: str) -> Optional[Dict]:
        """Get bridge status"""
        for tx in self.pending_bridges:
            if tx.bridge_id == bridge_id:
                return {"status": "pending", "bridge_id": bridge_id}
        for tx in self.completed_bridges:
            if tx.bridge_id == bridge_id:
                return {"status": "completed", "bridge_id": bridge_id, "tx_hash": tx.tx_hash}
        return None

# ======================================================
# LIQUIDITY POOLS
# ======================================================

@dataclass
class LiquidityPool:
    """Liquidity pool for swaps"""
    id: str
    chain: str
    token_a: str
    token_b: str
    reserve_a: float
    reserve_b: float
    fee: float = 0.3
    tvl: float = 0.0
    
    def calculate_output(self, amount_in: float, token_in: str) -> float:
        """Calculate output amount"""
        if token_in == self.token_a:
            reserve_in = self.reserve_a
            reserve_out = self.reserve_b
        else:
            reserve_in = self.reserve_b
            reserve_out = self.reserve_a
        
        amount_in_with_fee = amount_in * (1 - self.fee / 100)
        output = (amount_in_with_fee * reserve_out) / (reserve_in + amount_in_with_fee)
        return output

# ======================================================
# BLOCKCHAIN MODULE
# ======================================================

@dataclass
class Block:
    """Block structure"""
    index: int
    timestamp: float
    transactions: List[Transaction]
    previous_hash: str
    hash: str = ""
    nonce: int = 0
    difficulty: int = 4
    miner: str = ""
    reward: float = 0.0
    
    def calculate_hash(self) -> str:
        data = f"{self.index}{self.previous_hash}{self.nonce}{len(self.transactions)}"
        return hashlib.sha256(data.encode()).hexdigest()
    
    def mine(self) -> None:
        target = '0' * self.difficulty
        while self.hash[:self.difficulty] != target:
            self.nonce += 1
            self.hash = self.calculate_hash()
    
    def to_dict(self) -> dict:
        return {
            'index': self.index,
            'hash': self.hash[:16],
            'timestamp': self.timestamp,
            'transactions': len(self.transactions),
            'miner': self.miner[:16] if self.miner else 'system'
        }

class MultiChainBlockchain:
    """Multi-chain blockchain system"""
    
    def __init__(self, data_dir: str = "./data"):
        self.chain: List[Block] = []
        self.mempool: List[Transaction] = []
        self.balances: Dict[str, Dict[str, float]] = {}  # address -> {chain: balance}
        self.total_supply = 10_000_000.0
        self.fee_percent = 10
        self.fisher_price = 666
        self.owner_address = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
        self.owner_btc = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
        self.data_dir = data_dir
        self.bridge_manager = BridgeManager()
        self.pools: Dict[str, LiquidityPool] = {}
        
        # Initialize all chains
        self.networks = NETWORKS
        self._init_balances()
        self._init_pools()
        self._load_or_create()
    
    def _init_balances(self):
        """Initialize balances for all chains"""
        self.balances[self.owner_address] = {chain: 0 for chain in self.networks.keys()}
        self.balances[self.owner_address]['fisher'] = self.total_supply
        self.balances[self.owner_btc] = {'bitcoin': 0, 'fisher': 0}
    
    def _init_pools(self):
        """Initialize liquidity pools"""
        pool_id = 1
        for chain_name, network in self.networks.items():
            # Create FISHER pools on each chain
            pool = LiquidityPool(
                id=f"pool_{pool_id}",
                chain=chain_name,
                token_a="FISHER",
                token_b=network.native_token,
                reserve_a=1000000,
                reserve_b=1000000 / self.fisher_price,
                fee=0.3
            )
            self.pools[pool.id] = pool
            pool_id += 1
    
    def _load_or_create(self):
        """Load or create blockchain"""
        chain_file = os.path.join(self.data_dir, "multi_chain.dat")
        
        if os.path.exists(chain_file):
            try:
                with open(chain_file, 'rb') as f:
                    data = pickle.load(f)
                    self.chain = data['chain']
                    self.balances = data['balances']
                    print(f"Loaded {len(self.chain)} blocks")
            except:
                self._create_genesis_block()
        else:
            self._create_genesis_block()
    
    def _save(self):
        """Save blockchain"""
        chain_file = os.path.join(self.data_dir, "multi_chain.dat")
        try:
            with open(chain_file, 'wb') as f:
                pickle.dump({
                    'chain': self.chain,
                    'balances': self.balances
                }, f)
        except Exception as e:
            print(f"Save error: {e}")
    
    def _create_genesis_block(self):
        """Create genesis block"""
        coinbase_tx = Transaction(
            sender="system",
            recipient=self.owner_address,
            amount=self.total_supply,
            timestamp=time.time(),
            fee=0,
            tx_type=TxType.MINT,
            chain="fisher"
        )
        
        genesis = Block(
            index=0,
            timestamp=time.time(),
            transactions=[coinbase_tx],
            previous_hash="0" * 64,
            miner=self.owner_address,
            reward=self.total_supply
        )
        genesis.hash = genesis.calculate_hash()
        
        self.chain.append(genesis)
        self._save()
    
    def process_transaction(self, tx: Transaction) -> Tuple[bool, str]:
        """Process transaction"""
        balance = self.get_balance(tx.sender, tx.chain)
        if balance < tx.amount:
            return False, f"Insufficient balance: {balance:.2f} < {tx.amount:.2f}"
        
        self.mempool.append(tx)
        self.balances[tx.sender][tx.chain] = balance - tx.amount
        
        # Handle cross-chain
        if tx.target_chain:
            bridge_tx = self.bridge_manager.bridge_to_chain(tx, tx.target_chain)
            tx.bridge_data = {"bridge_id": bridge_tx.bridge_id}
        
        return True, tx.tx_hash
    
    def create_block(self) -> Optional[Block]:
        """Create new block"""
        if not self.mempool:
            return None
        
        coinbase = Transaction(
            sender="system",
            recipient=self.owner_address,
            amount=1.0,
            timestamp=time.time(),
            fee=0,
            tx_type=TxType.MINT,
            chain="fisher"
        )
        
        all_txs = [coinbase] + self.mempool.copy()
        total_fees = sum(tx.fee for tx in self.mempool)
        
        block = Block(
            index=len(self.chain),
            timestamp=time.time(),
            transactions=all_txs,
            previous_hash=self.chain[-1].hash,
            miner=self.owner_address,
            reward=1.0
        )
        block.mine()
        
        self.chain.append(block)
        
        # Process transactions
        for tx in self.mempool:
            net = tx.get_net_amount()
            self.balances[tx.recipient][tx.chain] = self.balances[tx.recipient].get(tx.chain, 0) + net
            self.balances[self.owner_address][tx.chain] = self.balances[self.owner_address].get(tx.chain, 0) + tx.fee
            
            # Bridge confirmation
            if tx.target_chain:
                self.bridge_manager.confirm_bridge(tx.bridge_data.get("bridge_id") if tx.bridge_data else None)
        
        self.balances[self.owner_address]['fisher'] += 1.0
        self.mempool = []
        self._save()
        
        return block
    
    def get_balance(self, address: str, chain: str = "fisher") -> float:
        """Get balance on specific chain"""
        if address not in self.balances:
            return 0.0
        return self.balances[address].get(chain, 0.0)
    
    def get_all_balances(self, address: str) -> Dict[str, float]:
        """Get balances on all chains"""
        if address not in self.balances:
            return {}
        return self.balances[address]
    
    def get_chain_info(self) -> dict:
        """Get chain information"""
        return {
            'height': len(self.chain) - 1,
            'blocks': len(self.chain),
            'pending': len(self.mempool),
            'total_supply': self.total_supply,
            'price': self.fisher_price,
            'fee': self.fee_percent,
            'owner': self.owner_address,
            'supported_chains': len(self.networks),
            'active_bridges': len(self.bridge_manager.pending_bridges)
        }
    
    def get_last_blocks(self, count: int = 10) -> List[dict]:
        """Get last blocks"""
        return [b.to_dict() for b in self.chain[-count:]]
    
    def get_transaction_history(self, address: str, limit: int = 50) -> List[dict]:
        """Get transaction history"""
        txs = []
        for block in self.chain:
            for tx in block.transactions:
                if tx.sender == address or tx.recipient == address:
                    txs.append(tx.to_dict())
        return txs[:limit]
    
    def get_supported_chains(self) -> List[dict]:
        """Get all supported chains"""
        chains = []
        for name, network in self.networks.items():
            chains.append({
                'name': network.name,
                'type': network.chain_type.value,
                'native_token': network.native_token,
                'chain_id': network.chain_id,
                'bridge_supported': network.bridge_supported
            })
        return chains
    
    def get_bridge_status(self, bridge_id: str) -> Optional[Dict]:
        """Get bridge status"""
        return self.bridge_manager.get_bridge_status(bridge_id)
    
    def swap(self, pool_id: str, amount: float, token_in: str) -> Tuple[bool, float, str]:
        """Swap tokens in liquidity pool"""
        if pool_id not in self.pools:
            return False, 0, "Pool not found"
        
        pool = self.pools[pool_id]
        output = pool.calculate_output(amount, token_in)
        
        # Update reserves
        if token_in == pool.token_a:
            pool.reserve_a += amount
            pool.reserve_b -= output
        else:
            pool.reserve_b += amount
            pool.reserve_a -= output
        
        return True, output, f"Swapped {amount} {token_in} for {output:.4f} {pool.token_b if token_in == pool.token_a else pool.token_a}"

# ======================================================
# GUI APPLICATION
# ======================================================

class FisherMultiChainGUI:
    """Main GUI Application with Multi-Chain Support"""
    
    def __init__(self):
        self.root = tk.Tk()
        self.root.title("🐟 Fisher Protocol - Multi-Chain Blockchain Node")
        self.root.geometry("1600x900")
        self.root.configure(bg='#0a0a0f')
        
        # Initialize blockchain
        self.blockchain = MultiChainBlockchain()
        self.running = True
        self.update_queue = queue.Queue()
        self.selected_chain = tk.StringVar(value="fisher")
        
        # Variables
        self.tx_from = tk.StringVar(value=self.blockchain.owner_address)
        self.tx_to = tk.StringVar()
        self.tx_amount = tk.StringVar()
        self.target_chain = tk.StringVar(value="ethereum")
        
        # Setup UI
        self.setup_ui()
        
        # Start background tasks
        self.start_background_tasks()
        
        # Start update loop
        self.update_ui()
        
        # Start main loop
        self.root.mainloop()
    
    def setup_ui(self):
        """Setup user interface"""
        # Configure styles
        self.root.columnconfigure(0, weight=1)
        self.root.rowconfigure(0, weight=1)
        
        # Notebook for tabs
        notebook = ttk.Notebook(self.root)
        notebook.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
        
        # Tab 1: Main Dashboard
        dashboard_frame = ttk.Frame(notebook)
        notebook.add(dashboard_frame, text="📊 Dashboard")
        self.setup_dashboard(dashboard_frame)
        
        # Tab 2: Multi-Chain
        chains_frame = ttk.Frame(notebook)
        notebook.add(chains_frame, text="🌐 Multi-Chain")
        self.setup_chains_tab(chains_frame)
        
        # Tab 3: Bridge
        bridge_frame = ttk.Frame(notebook)
        notebook.add(bridge_frame, text="🌉 Bridge")
        self.setup_bridge_tab(bridge_frame)
        
        # Tab 4: Swap
        swap_frame = ttk.Frame(notebook)
        notebook.add(swap_frame, text="💱 Swap")
        self.setup_swap_tab(swap_frame)
        
        # Tab 5: Staking
        stake_frame = ttk.Frame(notebook)
        notebook.add(stake_frame, text="💰 Staking")
        self.setup_stake_tab(stake_frame)
        
        # Tab 6: Logs
        logs_frame = ttk.Frame(notebook)
        notebook.add(logs_frame, text="📋 Logs")
        self.setup_logs_tab(logs_frame)
    
    def setup_dashboard(self, parent):
        """Setup dashboard tab"""
        # Left panel - Stats
        left_frame = ttk.LabelFrame(parent, text="Network Statistics", padding="10")
        left_frame.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
        
        self.stats_text = scrolledtext.ScrolledText(left_frame, width=40, height=20, 
                                                     font=('Courier', 10), bg='#0a0a0f', fg='#00ff00')
        self.stats_text.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S))
        
        # Center panel - Send transaction
        center_frame = ttk.LabelFrame(parent, text="Send Transaction", padding="10")
        center_frame.grid(row=0, column=1, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
        center_frame.columnconfigure(1, weight=1)
        
        # Chain selector
        ttk.Label(center_frame, text="Chain:").grid(row=0, column=0, sticky=tk.W, pady=5)
        chain_combo = ttk.Combobox(center_frame, textvariable=self.selected_chain, 
                                   values=['fisher'] + list(self.blockchain.networks.keys()))
        chain_combo.grid(row=0, column=1, sticky=(tk.W, tk.E), pady=5, padx=5)
        
        ttk.Label(center_frame, text="From:").grid(row=1, column=0, sticky=tk.W, pady=5)
        ttk.Entry(center_frame, textvariable=self.tx_from, width=50).grid(row=1, column=1, sticky=(tk.W, tk.E), pady=5, padx=5)
        
        ttk.Label(center_frame, text="To:").grid(row=2, column=0, sticky=tk.W, pady=5)
        ttk.Entry(center_frame, textvariable=self.tx_to, width=50).grid(row=2, column=1, sticky=(tk.W, tk.E), pady=5, padx=5)
        
        ttk.Label(center_frame, text="Amount (FISHER):").grid(row=3, column=0, sticky=tk.W, pady=5)
        ttk.Entry(center_frame, textvariable=self.tx_amount, width=20).grid(row=3, column=1, sticky=tk.W, pady=5, padx=5)
        
        # Buttons
        btn_frame = ttk.Frame(center_frame)
        btn_frame.grid(row=4, column=0, columnspan=2, pady=15)
        
        ttk.Button(btn_frame, text="📤 Send", command=self.send_transaction, width=12).pack(side=tk.LEFT, padx=5)
        
        # Transaction list
        ttk.Label(center_frame, text="Recent Transactions", font=('Arial', 10, 'bold')).grid(row=5, column=0, columnspan=2, sticky=tk.W, pady=10)
        
        columns = ('Hash', 'From', 'To', 'Amount', 'Chain', 'Status')
        self.tx_tree = ttk.Treeview(center_frame, columns=columns, show='headings', height=12)
        
        for col in columns:
            self.tx_tree.heading(col, text=col)
            self.tx_tree.column(col, width=100)
        
        self.tx_tree.grid(row=6, column=0, columnspan=2, sticky=(tk.W, tk.E, tk.N, tk.S), pady=5)
        
        # Right panel - Blocks
        right_frame = ttk.LabelFrame(parent, text="Recent Blocks", padding="10")
        right_frame.grid(row=0, column=2, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
        
        columns = ('Height', 'Hash', 'Txs', 'Time')
        self.block_tree = ttk.Treeview(right_frame, columns=columns, show='headings', height=25)
        
        for col in columns:
            self.block_tree.heading(col, text=col)
            self.block_tree.column(col, width=100)
        
        self.block_tree.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S), pady=5)
    
    def setup_chains_tab(self, parent):
        """Setup multi-chain tab"""
        # Chain list
        self.chain_tree = ttk.Treeview(parent, columns=('Name', 'Type', 'Token', 'Bridge'), show='headings', height=25)
        self.chain_tree.heading('Name', text='Chain Name')
        self.chain_tree.heading('Type', text='Type')
        self.chain_tree.heading('Token', text='Native Token')
        self.chain_tree.heading('Bridge', text='Bridge Support')
        self.chain_tree.column('Name', width=150)
        self.chain_tree.column('Type', width=100)
        self.chain_tree.column('Token', width=100)
        self.chain_tree.column('Bridge', width=100)
        self.chain_tree.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
        
        # Scrollbar
        scrollbar = ttk.Scrollbar(parent, orient=tk.VERTICAL, command=self.chain_tree.yview)
        scrollbar.grid(row=0, column=1, sticky=(tk.N, tk.S))
        self.chain_tree.configure(yscrollcommand=scrollbar.set)
        
        # Load chains
        self.update_chains_list()
    
    def setup_bridge_tab(self, parent):
        """Setup bridge tab"""
        ttk.Label(parent, text="Cross-Chain Bridge", font=('Arial', 14, 'bold')).grid(row=0, column=0, columnspan=2, pady=10)
        
        ttk.Label(parent, text="From Chain:").grid(row=1, column=0, sticky=tk.W, pady=5, padx=10)
        self.bridge_from = ttk.Combobox(parent, values=['fisher'] + list(self.blockchain.networks.keys()), width=20)
        self.bridge_from.grid(row=1, column=1, sticky=tk.W, pady=5, padx=10)
        self.bridge_from.set('fisher')
        
        ttk.Label(parent, text="To Chain:").grid(row=2, column=0, sticky=tk.W, pady=5, padx=10)
        self.bridge_to = ttk.Combobox(parent, values=list(self.blockchain.networks.keys()), width=20)
        self.bridge_to.grid(row=2, column=1, sticky=tk.W, pady=5, padx=10)
        self.bridge_to.set('ethereum')
        
        ttk.Label(parent, text="Amount (FISHER):").grid(row=3, column=0, sticky=tk.W, pady=5, padx=10)
        self.bridge_amount = ttk.Entry(parent, width=20)
        self.bridge_amount.grid(row=3, column=1, sticky=tk.W, pady=5, padx=10)
        
        ttk.Label(parent, text="Recipient Address:").grid(row=4, column=0, sticky=tk.W, pady=5, padx=10)
        self.bridge_recipient = ttk.Entry(parent, width=50)
        self.bridge_recipient.grid(row=4, column=1, sticky=tk.W, pady=5, padx=10)
        
        ttk.Button(parent, text="🌉 Bridge", command=self.do_bridge, width=15).grid(row=5, column=0, columnspan=2, pady=20)
        
        # Bridge status
        self.bridge_status = scrolledtext.ScrolledText(parent, height=10, width=70, font=('Courier', 9), bg='#0a0a0f', fg='#00ff00')
        self.bridge_status.grid(row=6, column=0, columnspan=2, pady=10)
    
    def setup_swap_tab(self, parent):
        """Setup swap tab"""
        ttk.Label(parent, text="Token Swap", font=('Arial', 14, 'bold')).grid(row=0, column=0, columnspan=2, pady=10)
        
        ttk.Label(parent, text="From Token:").grid(row=1, column=0, sticky=tk.W, pady=5, padx=10)
        self.swap_from = ttk.Combobox(parent, values=['FISHER', 'ETH', 'BTC', 'BNB', 'SOL', 'USDT'], width=15)
        self.swap_from.grid(row=1, column=1, sticky=tk.W, pady=5, padx=10)
        self.swap_from.set('FISHER')
        
        ttk.Label(parent, text="To Token:").grid(row=2, column=0, sticky=tk.W, pady=5, padx=10)
        self.swap_to = ttk.Combobox(parent, values=['ETH', 'BTC', 'BNB', 'SOL', 'USDT', 'FISHER'], width=15)
        self.swap_to.grid(row=2, column=1, sticky=tk.W, pady=5, padx=10)
        self.swap_to.set('ETH')
        
        ttk.Label(parent, text="Amount:").grid(row=3, column=0, sticky=tk.W, pady=5, padx=10)
        self.swap_amount = ttk.Entry(parent, width=20)
        self.swap_amount.grid(row=3, column=1, sticky=tk.W, pady=5, padx=10)
        
        ttk.Button(parent, text="💱 Swap", command=self.do_swap, width=15).grid(row=4, column=0, columnspan=2, pady=20)
        
        self.swap_result = ttk.Label(parent, text="", font=('Arial', 10))
        self.swap_result.grid(row=5, column=0, columnspan=2, pady=10)
    
    def setup_stake_tab(self, parent):
        """Setup staking tab"""
        ttk.Label(parent, text="Staking", font=('Arial', 14, 'bold')).grid(row=0, column=0, columnspan=2, pady=10)
        
        ttk.Label(parent, text="Validator:").grid(row=1, column=0, sticky=tk.W, pady=5, padx=10)
        self.stake_validator = ttk.Combobox(parent, values=[
            'Fisher Validator 1 (12% APR)',
            'Fisher Validator 2 (10% APR)',
            'Fisher Validator 3 (8% APR)'
        ], width=30)
        self.stake_validator.grid(row=1, column=1, sticky=tk.W, pady=5, padx=10)
        
        ttk.Label(parent, text="Amount to Stake:").grid(row=2, column=0, sticky=tk.W, pady=5, padx=10)
        self.stake_amount = ttk.Entry(parent, width=20)
        self.stake_amount.grid(row=2, column=1, sticky=tk.W, pady=5, padx=10)
        
        ttk.Button(parent, text="💰 Stake", command=self.do_stake, width=15).grid(row=3, column=0, columnspan=2, pady=20)
        
        self.stake_result = ttk.Label(parent, text="", font=('Arial', 10))
        self.stake_result.grid(row=4, column=0, columnspan=2, pady=10)
    
    def setup_logs_tab(self, parent):
        """Setup logs tab"""
        self.log_text = scrolledtext.ScrolledText(parent, height=30, font=('Courier', 9), bg='#0a0a0f', fg='#00ff00')
        self.log_text.grid(row=0, column=0, sticky=(tk.W, tk.E, tk.N, tk.S), padx=5, pady=5)
    
    def start_background_tasks(self):
        """Start background threads"""
        def miner_loop():
            while self.running:
                time.sleep(6)
                if len(self.blockchain.mempool) > 0:
                    block = self.blockchain.create_block()
                    if block:
                        self.update_queue.put(('block', block))
                        self.log(f"✅ Block #{block.index} mined with {len(block.transactions)} transactions")
        
        def updater_loop():
            while self.running:
                time.sleep(2)
                self.update_queue.put(('stats', None))
        
        threading.Thread(target=miner_loop, daemon=True).start()
        threading.Thread(target=updater_loop, daemon=True).start()
    
    def update_ui(self):
        """Update UI periodically"""
        try:
            while True:
                event, data = self.update_queue.get_nowait()
                if event == 'stats':
                    self.update_stats()
                    self.update_blocks()
                    self.update_transactions()
                elif event == 'block':
                    self.update_blocks()
                    self.update_transactions()
        except queue.Empty:
            pass
        
        self.root.after(1000, self.update_ui)
    
    def update_stats(self):
        """Update statistics display"""
        info = self.blockchain.get_chain_info()
        balance = self.blockchain.get_balance(self.tx_from.get(), self.selected_chain.get())
        
        stats = f"""
╔══════════════════════════════════════════════════════════════════╗
║              FISHER PROTOCOL - MULTI-CHAIN NETWORK               ║
╠══════════════════════════════════════════════════════════════════╣
║  Block Height:     {info['height']:,}                                            
║  Total Blocks:     {info['blocks']:,}                                            
║  Pending Txs:      {info['pending']:,}                                            
║  Total Supply:     {info['total_supply']:,.0f} FISHER                                  
╠══════════════════════════════════════════════════════════════════╣
║  Price:            ${info['price']} USD                                            
║  Fee:              {info['fee']}%                                                
║  Owner Address:    {info['owner'][:20]}...                                     
║  Supported Chains: {info['supported_chains']}                                         
║  Active Bridges:   {info['active_bridges']}                                         
╠══════════════════════════════════════════════════════════════════╣
║  Your Balance:     {balance:,.2f} FISHER (on {self.selected_chain.get()})                      
╚══════════════════════════════════════════════════════════════════╝
"""
        self.stats_text.delete(1.0, tk.END)
        self.stats_text.insert(1.0, stats)
    
    def update_blocks(self):
        """Update blocks display"""
        for item in self.block_tree.get_children():
            self.block_tree.delete(item)
        
        for block in self.blockchain.get_last_blocks(20):
            time_str = datetime.fromtimestamp(block['timestamp']).strftime('%H:%M:%S')
            self.block_tree.insert('', tk.END, values=(
                block['index'],
                block['hash'],
                block['transactions'],
                time_str
            ))
    
    def update_transactions(self):
        """Update transactions display"""
        for item in self.tx_tree.get_children():
            self.tx_tree.delete(item)
        
        txs = self.blockchain.get_transaction_history(self.tx_from.get(), 20)
        for tx in txs:
            self.tx_tree.insert('', tk.END, values=(
                tx['hash'][:12],
                tx['from'][:12],
                tx['to'][:12],
                f"{tx['amount']:.2f}",
                tx.get('chain', 'fisher'),
                tx['status']
            ))
    
    def update_chains_list(self):
        """Update chains list"""
        for item in self.chain_tree.get_children():
            self.chain_tree.delete(item)
        
        chains = self.blockchain.get_supported_chains()
        for chain in chains:
            self.chain_tree.insert('', tk.END, values=(
                chain['name'],
                chain['type'],
                chain['native_token'],
                '✅' if chain['bridge_supported'] else '❌'
            ))
    
    def send_transaction(self):
        """Send transaction"""
        try:
            to_addr = self.tx_to.get().strip()
            amount = float(self.tx_amount.get())
            chain = self.selected_chain.get()
            
            if not to_addr:
                messagebox.showerror("Error", "Please enter recipient address")
                return
            
            if amount <= 0:
                messagebox.showerror("Error", "Amount must be positive")
                return
            
            tx = Transaction(
                sender=self.tx_from.get(),
                recipient=to_addr,
                amount=amount,
                timestamp=time.time(),
                chain=chain
            )
            
            success, result = self.blockchain.process_transaction(tx)
            
            if success:
                self.log(f"✅ Transaction sent on {chain}: {result[:16]}...")
                messagebox.showinfo("Success", f"Transaction sent!\nHash: {result}")
                self.tx_to.set("")
                self.tx_amount.set("")
                self.update_stats()
            else:
                messagebox.showerror("Error", result)
                
        except ValueError:
            messagebox.showerror("Error", "Invalid amount")
    
    def do_bridge(self):
        """Execute bridge transaction"""
        try:
            from_chain = self.bridge_from.get()
            to_chain = self.bridge_to.get()
            amount = float(self.bridge_amount.get())
            recipient = self.bridge_recipient.get()
            
            if not recipient:
                messagebox.showerror("Error", "Please enter recipient address")
                return
            
            if amount <= 0:
                messagebox.showerror("Error", "Amount must be positive")
                return
            
            fee = amount * 0.1
            net_amount = amount - fee
            
            tx = Transaction(
                sender=self.tx_from.get(),
                recipient=recipient,
                amount=amount,
                timestamp=time.time(),
                chain=from_chain,
                target_chain=to_chain
            )
            
            success, result = self.blockchain.process_transaction(tx)
            
            if success:
                self.bridge_status.insert(tk.END, f"\n[{datetime.now().strftime('%H:%M:%S')}] Bridge initiated!\n")
                self.bridge_status.insert(tk.END, f"  From: {from_chain} → To: {to_chain}\n")
                self.bridge_status.insert(tk.END, f"  Amount: {net_amount:.2f} FISHER (fee: {fee:.2f})\n")
                self.bridge_status.insert(tk.END, f"  Bridge ID: {result}\n")
                self.bridge_status.insert(tk.END, f"  Recipient: {recipient}\n")
                self.bridge_status.see(tk.END)
                
                self.log(f"🌉 Bridge: {amount} FISHER from {from_chain} to {to_chain}")
                messagebox.showinfo("Success", f"Bridge transaction initiated!\nBridge ID: {result}\nWill arrive in 2-5 minutes")
                
                self.bridge_amount.set("")
                self.bridge_recipient.set("")
            else:
                messagebox.showerror("Error", result)
                
        except ValueError:
            messagebox.showerror("Error", "Invalid amount")
    
    def do_swap(self):
        """Execute swap"""
        try:
            from_token = self.swap_from.get()
            to_token = self.swap_to.get()
            amount = float(self.swap_amount.get())
            
            if amount <= 0:
                messagebox.showerror("Error", "Amount must be positive")
                return
            
            # Find pool
            pool_id = None
            for pid, pool in self.blockchain.pools.items():
                if (pool.token_a == from_token and pool.token_b == to_token) or \
                   (pool.token_a == to_token and pool.token_b == from_token):
                    pool_id = pid
                    break
            
            if not pool_id:
                self.swap_result.config(text="No liquidity pool found for this pair")
                return
            
            success, output, message = self.blockchain.swap(pool_id, amount, from_token)
            
            if success:
                fee = amount * 0.003  # 0.3% pool fee
                self.swap_result.config(
                    text=f"✅ Swapped {amount:.2f} {from_token} → {output:.4f} {to_token}\nPool fee: {fee:.4f} {from_token}"
                )
                self.log(f"💱 Swap: {amount} {from_token} → {output:.4f} {to_token}")
            else:
                self.swap_result.config(text=f"❌ Swap failed: {message}")
                
        except ValueError:
            messagebox.showerror("Error", "Invalid amount")
    
    def do_stake(self):
        """Execute staking"""
        try:
            validator = self.stake_validator.get()
            amount = float(self.stake_amount.get())
            
            if amount <= 0:
                messagebox.showerror("Error", "Amount must be positive")
                return
            
            # Extract APR
            apr = 12
            if '10%' in validator:
                apr = 10
            elif '8%' in validator:
                apr = 8
            
            daily = amount * apr / 100 / 365
            yearly = amount * apr / 100
            
            self.stake_result.config(
                text=f"✅ Staked {amount:.2f} FISHER to {validator}\n"
                     f"APR: {apr}%\n"
                     f"Daily reward: {daily:.4f} FISHER\n"
                     f"Yearly reward: {yearly:.2f} FISHER"
            )
            
            self.log(f"💰 Staked {amount} FISHER to {validator}")
            self.stake_amount.set("")
            
        except ValueError:
            messagebox.showerror("Error", "Invalid amount")
    
    def log(self, message: str):
        """Add log message"""
        timestamp = datetime.now().strftime("%H:%M:%S")
        self.log_text.insert(tk.END, f"[{timestamp}] {message}\n")
        self.log_text.see(tk.END)

# ======================================================
# MAIN ENTRY POINT
# ======================================================

def main():
    """Main entry point"""
    print("=" * 70)
    print("🐟 FISHER PROTOCOL - MULTI-CHAIN BLOCKCHAIN SYSTEM")
    print("=" * 70)
    print(f"Owner EVM: 0x1F51415288f00e50161882A7702D8511208B3Dd8")
    print(f"Owner BTC: bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef")
    print(f"Price: $666 FISHER")
    print(f"Fee: 10%")
    print("=" * 70)
    print(f"Supported Chains: {len(NETWORKS)} networks")
    print("  - EVM: Ethereum, BSC, Polygon, Arbitrum, Optimism, Base, Avalanche...")
    print("  - Bitcoin: Bitcoin, Litecoin, Dogecoin")
    print("  - Cosmos: Cosmos Hub, Osmosis, Juno, Secret...")
    print("  - Solana, TRON, Polkadot, NEAR, Aptos, TON, Cardano...")
    print("=" * 70)
    print("Starting Multi-Chain GUI...")
    
    # Start GUI
    app = FisherMultiChainGUI()

if __name__ == "__main__":
    main()
