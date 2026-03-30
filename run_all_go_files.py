#!/usr/bin/env python3
"""
Fisher Protocol - Complete Go Files Launcher
Runs all Go blockchain files: main.go, blockchain.go, miner.go, etc.
"""

import os
import sys
import json
import time
import signal
import subprocess
import threading
import logging
import socket
import webbrowser
import shutil
from pathlib import Path
from typing import Dict, List, Optional, Tuple
from dataclasses import dataclass, asdict
from datetime import datetime
import queue
import atexit

# ======================================================
# CONFIGURATION
# ======================================================

@dataclass
class Config:
    """Configuration for Go launcher"""
    # Network settings
    chain_id: str = "FISHER"
    chain_name: str = "Fisher Protocol"
    rpc_port: int = 8545
    p2p_port: int = 26656
    api_port: int = 8080
    ws_port: int = 8081
    grpc_port: int = 9090
    
    # Owner addresses
    owner_address: str = "0x1F51415288f00e50161882A7702D8511208B3Dd8"
    owner_btc: str = "bc1ptyyym63gsr6x4ndgfqsq34gv6a6s7t439546t7z9ydg4xjefxwcqg263ef"
    
    # Blockchain parameters
    initial_supply: int = 10_000_000
    block_time: int = 6
    fee_percent: int = 10
    fisher_price: float = 666.0
    
    # Data directories
    data_dir: str = "./data"
    log_dir: str = "./logs"
    go_dir: str = "."
    
    # Features
    enable_mining: bool = True
    enable_bridge: bool = True
    enable_python_api: bool = True
    enable_websocket: bool = True
    
    def to_dict(self) -> dict:
        return asdict(self)
    
    def save(self, filename: str):
        with open(filename, 'w') as f:
            json.dump(self.to_dict(), f, indent=2)

# ======================================================
# GO FILES LIST
# ======================================================

GO_FILES = [
    "main.go",
    "FISHER_mainnet.go",
    "block.go",
    "blockchain.go",
    "fisher-cosmos-full.go",
    "genesis-block.go",
    "genesis-only.go",
    "keys.go",
    "mainblockchain.go",
    "miner.go",
    "mint-10million.go",
    "one-time-send.go",
    "p2p.go",
    "transaction.go",
    "utxo.go"
]

class GoFileManager:
    """Manages Go files and their dependencies"""
    
    def __init__(self, go_dir: str = "."):
        self.go_dir = Path(go_dir)
        self.go_files = GO_FILES
        self.logger = logging.getLogger("GoFileManager")
    
    def check_files_exist(self) -> Dict[str, bool]:
        """Check which Go files exist"""
        results = {}
        for filename in self.go_files:
            filepath = self.go_dir / filename
            results[filename] = filepath.exists()
            if not filepath.exists():
                self.logger.warning(f"File not found: {filename}")
        return results
    
    def get_main_files(self) -> List[str]:
        """Get all files with main() function"""
        main_files = []
        for filename in self.go_files:
            filepath = self.go_dir / filename
            if filepath.exists():
                try:
                    with open(filepath, 'r') as f:
                        content = f.read()
                        if 'package main' in content and 'func main()' in content:
                            main_files.append(filename)
                except Exception:
                    pass
        return main_files
    
    def get_dependencies(self, filename: str) -> List[str]:
        """Get dependencies of a Go file"""
        deps = []
        filepath = self.go_dir / filename
        if not filepath.exists():
            return deps
        
        try:
            with open(filepath, 'r') as f:
                content = f.read()
                import re
                imports = re.findall(r'import\s+["\']([^"\']+)["\']', content)
                imports += re.findall(r'import\s*\(\s*([^)]+)\)', content)
                deps = imports
        except Exception:
            pass
        
        return deps

# ======================================================
# PROCESS MANAGER
# ======================================================

class ProcessInfo:
    """Information about a running process"""
    def __init__(self, name: str, process: subprocess.Popen, log_file: str, port: int = None):
        self.name = name
        self.process = process
        self.log_file = log_file
        self.port = port
        self.start_time = time.time()
        self.status = "running"
        self.pid = process.pid
    
    def is_running(self) -> bool:
        return self.process.poll() is None
    
    def stop(self):
        if self.is_running():
            self.process.terminate()
            try:
                self.process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.process.kill()
        self.status = "stopped"
    
    def get_uptime(self) -> float:
        return time.time() - self.start_time

class ProcessManager:
    """Manages multiple Go processes"""
    
    def __init__(self, log_dir: str = "./logs"):
        self.processes: Dict[str, ProcessInfo] = {}
        self.log_dir = Path(log_dir)
        self.log_dir.mkdir(exist_ok=True)
        self._lock = threading.RLock()
        self.logger = self._setup_logger()
    
    def _setup_logger(self) -> logging.Logger:
        logger = logging.getLogger("ProcessManager")
        logger.setLevel(logging.INFO)
        
        log_file = self.log_dir / "process_manager.log"
        fh = logging.FileHandler(log_file)
        fh.setLevel(logging.INFO)
        
        ch = logging.StreamHandler()
        ch.setLevel(logging.INFO)
        
        formatter = logging.Formatter('%(asctime)s - %(name)s - %(levelname)s - %(message)s')
        fh.setFormatter(formatter)
        ch.setFormatter(formatter)
        
        logger.addHandler(fh)
        logger.addHandler(ch)
        
        return logger
    
    def start_process(self, name: str, cmd: List[str], port: int = None, 
                      env: Dict = None) -> bool:
        """Start a new process"""
        with self._lock:
            if name in self.processes and self.processes[name].is_running():
                self.logger.warning(f"Process {name} already running")
                return False
            
            log_file = self.log_dir / f"{name}.log"
            log_handle = open(log_file, 'a')
            
            # Set environment
            process_env = os.environ.copy()
            if env:
                process_env.update(env)
            
            try:
                self.logger.info(f"Starting {name}: {' '.join(cmd)}")
                
                process = subprocess.Popen(
                    cmd,
                    stdout=log_handle,
                    stderr=subprocess.STDOUT,
                    stdin=subprocess.DEVNULL,
                    cwd=".",
                    env=process_env,
                    text=True
                )
                
                self.processes[name] = ProcessInfo(name, process, str(log_file), port)
                self.logger.info(f"✅ {name} started with PID {process.pid}")
                return True
                
            except Exception as e:
                self.logger.error(f"Failed to start {name}: {e}")
                log_handle.close()
                return False
    
    def stop_process(self, name: str) -> bool:
        """Stop a process"""
        with self._lock:
            if name not in self.processes:
                self.logger.warning(f"Process {name} not found")
                return False
            
            proc_info = self.processes[name]
            if not proc_info.is_running():
                self.logger.warning(f"Process {name} is not running")
                return False
            
            self.logger.info(f"Stopping {name} (PID: {proc_info.pid})")
            proc_info.stop()
            self.logger.info(f"✅ {name} stopped")
            return True
    
    def stop_all(self):
        """Stop all processes"""
        self.logger.info("Stopping all processes...")
        for name in list(self.processes.keys()):
            self.stop_process(name)
        self.logger.info("All processes stopped")
    
    def get_status(self) -> Dict[str, dict]:
        """Get status of all processes"""
        status = {}
        with self._lock:
            for name, proc_info in self.processes.items():
                status[name] = {
                    'name': name,
                    'pid': proc_info.pid,
                    'running': proc_info.is_running(),
                    'uptime': proc_info.get_uptime(),
                    'log_file': proc_info.log_file,
                    'port': proc_info.port
                }
        return status
    
    def get_logs(self, name: str, lines: int = 50) -> List[str]:
        """Get logs for a process"""
        if name not in self.processes:
            return []
        
        log_file = self.processes[name].log_file
        try:
            with open(log_file, 'r') as f:
                all_lines = f.readlines()
                return all_lines[-lines:]
        except Exception as e:
            return [f"Error reading logs: {e}"]

# ======================================================
# GO BUILDER
# ======================================================

class GoBuilder:
    """Builds Go files"""
    
    def __init__(self, go_dir: str = "."):
        self.go_dir = Path(go_dir)
        self.logger = logging.getLogger("GoBuilder")
        self.built_binaries = {}
    
    def check_go_installed(self) -> bool:
        """Check if Go is installed"""
        try:
            result = subprocess.run(["go", "version"], capture_output=True, text=True)
            if result.returncode == 0:
                version = result.stdout.strip()
                self.logger.info(f"Go found: {version}")
                return True
        except FileNotFoundError:
            pass
        
        self.logger.error("Go is not installed. Please install Go 1.21+")
        return False
    
    def build_file(self, filename: str) -> bool:
        """Build a single Go file"""
        filepath = self.go_dir / filename
        if not filepath.exists():
            self.logger.error(f"File not found: {filename}")
            return False
        
        name = Path(filename).stem
        output = self.go_dir / name
        
        self.logger.info(f"Building {filename} -> {output}")
        
        cmd = ["go", "build", "-o", str(output), str(filepath)]
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, cwd=self.go_dir)
            if result.returncode == 0:
                self.built_binaries[name] = str(output)
                self.logger.info(f"✅ Built {name}")
                return True
            else:
                self.logger.error(f"Failed to build {name}: {result.stderr}")
                return False
        except Exception as e:
            self.logger.error(f"Error building {name}: {e}")
            return False
    
    def build_all(self) -> Dict[str, bool]:
        """Build all Go files"""
        results = {}
        
        # First, build dependencies
        self.logger.info("Building Go files...")
        
        # Build main files first
        main_files = ["main.go", "mainblockchain.go", "FISHER_mainnet.go", 
                      "fisher-cosmos-full.go", "genesis-block.go", "one-time-send.go"]
        
        for filename in main_files:
            if Path(self.go_dir / filename).exists():
                results[filename] = self.build_file(filename)
        
        # Build other files
        other_files = ["block.go", "blockchain.go", "keys.go", "miner.go", 
                       "p2p.go", "transaction.go", "utxo.go"]
        
        for filename in other_files:
            if Path(self.go_dir / filename).exists():
                results[filename] = self.build_file(filename)
        
        success_count = sum(1 for v in results.values() if v)
        total_count = len(results)
        
        self.logger.info(f"Built {success_count}/{total_count} Go files")
        
        return results
    
    def get_binary_path(self, name: str) -> Optional[str]:
        """Get path to built binary"""
        return self.built_binaries.get(name)

# ======================================================
# MAIN LAUNCHER
# ======================================================

class FisherGoLauncher:
    """Main launcher for Go blockchain files"""
    
    def __init__(self, config_file: str = "config.json"):
        self.config = self._load_config(config_file)
        self.process_manager = ProcessManager(self.config.log_dir)
        self.go_builder = GoBuilder(self.config.go_dir)
        self.file_manager = GoFileManager(self.config.go_dir)
        self.output_queue = queue.Queue()
        self.running = True
        self._setup_logging()
        
        # Register cleanup
        atexit.register(self.cleanup)
        signal.signal(signal.SIGINT, self.signal_handler)
        signal.signal(signal.SIGTERM, self.signal_handler)
    
    def _load_config(self, config_file: str) -> Config:
        """Load configuration from file"""
        if os.path.exists(config_file):
            try:
                with open(config_file, 'r') as f:
                    data = json.load(f)
                    return Config(**data)
            except Exception as e:
                print(f"Error loading config: {e}")
        
        # Create default config
        config = Config()
        config.save(config_file)
        return config
    
    def _setup_logging(self):
        """Setup logging"""
        log_file = Path(self.config.log_dir) / "launcher.log"
        log_file.parent.mkdir(exist_ok=True)
        
        logging.basicConfig(
            level=logging.INFO,
            format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
            handlers=[
                logging.FileHandler(log_file),
                logging.StreamHandler()
            ]
        )
        self.logger = logging.getLogger("FisherLauncher")
    
    def check_prerequisites(self) -> bool:
        """Check all prerequisites"""
        self.logger.info("Checking prerequisites...")
        
        # Check Go
        if not self.go_builder.check_go_installed():
            self.logger.error("Go is required to run blockchain node")
            return False
        
        # Check Go files exist
        file_status = self.file_manager.check_files_exist()
        missing = [f for f, exists in file_status.items() if not exists]
        if missing:
            self.logger.warning(f"Missing files: {missing}")
        
        # Check ports
        ports = [self.config.rpc_port, self.config.p2p_port, 
                 self.config.api_port, self.config.ws_port, self.config.grpc_port]
        
        for port in ports:
            if self._is_port_in_use(port):
                self.logger.warning(f"Port {port} is already in use")
        
        self.logger.info("✅ Prerequisites check passed")
        return True
    
    def _is_port_in_use(self, port: int) -> bool:
        """Check if port is in use"""
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
            try:
                s.bind(('localhost', port))
                return False
            except socket.error:
                return True
    
    def build_all_go_files(self) -> bool:
        """Build all Go files"""
        self.logger.info("Building Go files...")
        results = self.go_builder.build_all()
        
        success_count = sum(1 for v in results.values() if v)
        total_count = len(results)
        
        if success_count == 0:
            self.logger.error("No Go files were built successfully")
            return False
        
        return True
    
    def start_main_node(self) -> bool:
        """Start the main blockchain node (main.go)"""
        self.logger.info("Starting main blockchain node...")
        
        # Build main.go if not built
        binary = self.go_builder.get_binary_path("main")
        if not binary:
            if not self.go_builder.build_file("main.go"):
                self.logger.error("Failed to build main.go")
                return False
            binary = self.go_builder.get_binary_path("main")
        
        if not binary or not Path(binary).exists():
            self.logger.error("Main binary not found")
            return False
        
        args = [
            str(binary),
            "--chain-id", self.config.chain_id,
            "--rpc-port", str(self.config.rpc_port),
            "--p2p-port", str(self.config.p2p_port),
            "--data-dir", self.config.data_dir,
            "--owner", self.config.owner_address
        ]
        
        if self.config.enable_mining:
            args.append("--mining")
        
        return self.process_manager.start_process("main-node", args, self.config.rpc_port)
    
    def start_cosmos_node(self) -> bool:
        """Start Cosmos-based node (fisher-cosmos-full.go)"""
        self.logger.info("Starting Cosmos blockchain node...")
        
        binary = self.go_builder.get_binary_path("fisher-cosmos-full")
        if not binary:
            if not self.go_builder.build_file("fisher-cosmos-full.go"):
                self.logger.warning("fisher-cosmos-full.go not found or failed to build")
                return False
            binary = self.go_builder.get_binary_path("fisher-cosmos-full")
        
        if not binary or not Path(binary).exists():
            return False
        
        args = [
            str(binary),
            "--port", str(self.config.api_port),
            "--rpc-port", str(self.config.rpc_port)
        ]
        
        return self.process_manager.start_process("cosmos-node", args, self.config.rpc_port)
    
    def start_miner(self) -> bool:
        """Start miner (miner.go)"""
        if not self.config.enable_mining:
            return True
        
        self.logger.info("Starting miner...")
        
        binary = self.go_builder.get_binary_path("miner")
        if not binary:
            if not self.go_builder.build_file("miner.go"):
                self.logger.warning("miner.go not found")
                return False
            binary = self.go_builder.get_binary_path("miner")
        
        if not binary or not Path(binary).exists():
            return False
        
        args = [
            str(binary),
            "--address", self.config.owner_address,
            "--threads", "4"
        ]
        
        return self.process_manager.start_process("miner", args)
    
    def start_p2p_node(self) -> bool:
        """Start P2P node (p2p.go)"""
        self.logger.info("Starting P2P node...")
        
        binary = self.go_builder.get_binary_path("p2p")
        if not binary:
            if not self.go_builder.build_file("p2p.go"):
                self.logger.warning("p2p.go not found")
                return False
            binary = self.go_builder.get_binary_path("p2p")
        
        if not binary or not Path(binary).exists():
            return False
        
        args = [
            str(binary),
            "--port", str(self.config.p2p_port),
            "--seed", "localhost:26656"
        ]
        
        return self.process_manager.start_process("p2p-node", args, self.config.p2p_port)
    
    def start_genesis_block(self) -> bool:
        """Create genesis block (genesis-block.go)"""
        self.logger.info("Creating genesis block...")
        
        binary = self.go_builder.get_binary_path("genesis-block")
        if not binary:
            if not self.go_builder.build_file("genesis-block.go"):
                self.logger.warning("genesis-block.go not found")
                return False
            binary = self.go_builder.get_binary_path("genesis-block")
        
        if not binary or not Path(binary).exists():
            return False
        
        # Run once and exit
        args = [str(binary)]
        try:
            result = subprocess.run(args, capture_output=True, text=True, timeout=30)
            self.logger.info(f"Genesis block created: {result.stdout}")
            return True
        except Exception as e:
            self.logger.error(f"Failed to create genesis block: {e}")
            return False
    
    def start_one_time_send(self) -> bool:
        """One-time send transaction (one-time-send.go)"""
        self.logger.info("Running one-time send...")
        
        binary = self.go_builder.get_binary_path("one-time-send")
        if not binary:
            if not self.go_builder.build_file("one-time-send.go"):
                return False
            binary = self.go_builder.get_binary_path("one-time-send")
        
        if not binary or not Path(binary).exists():
            return False
        
        args = [
            str(binary),
            "--from", self.config.owner_address,
            "--to", "0xRecipientAddress",
            "--amount", "1000"
        ]
        
        try:
            result = subprocess.run(args, capture_output=True, text=True, timeout=30)
            self.logger.info(f"One-time send completed: {result.stdout}")
            return True
        except Exception as e:
            self.logger.error(f"One-time send failed: {e}")
            return False
    
    def start_mint_10million(self) -> bool:
        """Mint 10 million FISHER (mint-10million.go)"""
        self.logger.info("Minting 10,000,000 FISHER...")
        
        binary = self.go_builder.get_binary_path("mint-10million")
        if not binary:
            if not self.go_builder.build_file("mint-10million.go"):
                self.logger.warning("mint-10million.go not found")
                return False
            binary = self.go_builder.get_binary_path("mint-10million")
        
        if not binary or not Path(binary).exists():
            return False
        
        args = [str(binary)]
        try:
            result = subprocess.run(args, capture_output=True, text=True, timeout=30)
            self.logger.info(f"Mint completed: {result.stdout}")
            return True
        except Exception as e:
            self.logger.error(f"Mint failed: {e}")
            return False
    
    def start_python_api(self) -> bool:
        """Start Python API server"""
        if not self.config.enable_python_api:
            return True
        
        self.logger.info("Starting Python API server...")
        
        # Find main.py or api.py
        python_files = list(Path(".").glob("*.py"))
        api_file = None
        
        for f in python_files:
            if f.name in ['main.py', 'api.py', 'server.py']:
                api_file = f
                break
        
        if not api_file:
            self.logger.warning("No Python API file found")
            return False
        
        cmd = ["python3", str(api_file), "--port", str(self.config.api_port)]
        
        return self.process_manager.start_process("python-api", cmd, self.config.api_port)
    
    def start_all(self):
        """Start all components"""
        self.logger.info("=" * 70)
        self.logger.info("🐟 FISHER PROTOCOL - GO FILES LAUNCHER")
        self.logger.info("=" * 70)
        self.logger.info(f"Chain ID: {self.config.chain_id}")
        self.logger.info(f"Owner: {self.config.owner_address}")
        self.logger.info(f"RPC Port: {self.config.rpc_port}")
        self.logger.info(f"P2P Port: {self.config.p2p_port}")
        self.logger.info(f"API Port: {self.config.api_port}")
        self.logger.info(f"WebSocket Port: {self.config.ws_port}")
        self.logger.info("=" * 70)
        
        # Check prerequisites
        if not self.check_prerequisites():
            self.logger.error("Prerequisites check failed")
            return False
        
        # Build Go files
        if not self.build_all_go_files():
            self.logger.error("Failed to build Go files")
            return False
        
        # Create directories
        Path(self.config.data_dir).mkdir(exist_ok=True)
        
        # Start components in order
        components = [
            ("Genesis Block", self.start_genesis_block),
            ("Mint 10M", self.start_mint_10million),
            ("Main Node", self.start_main_node),
            ("Cosmos Node", self.start_cosmos_node),
            ("P2P Node", self.start_p2p_node),
            ("Miner", self.start_miner),
            ("Python API", self.start_python_api),
            ("One-Time Send", self.start_one_time_send),
        ]
        
        started = 0
        for name, starter in components:
            self.logger.info(f"Starting {name}...")
            if starter():
                started += 1
                self.logger.info(f"✅ {name} started")
            else:
                self.logger.warning(f"⚠️ {name} skipped or failed")
        
        self.logger.info("=" * 70)
        self.logger.info(f"Started {started}/{len(components)} components")
        self.logger.info("=" * 70)
        
        # Open browser if Python API is running
        if self.config.enable_python_api and started > 0:
            webbrowser.open(f"http://localhost:{self.config.api_port}")
        
        return started > 0
    
    def stop_all(self):
        """Stop all components"""
        self.logger.info("Stopping all components...")
        self.process_manager.stop_all()
        self.logger.info("✅ All components stopped")
    
    def show_status(self):
        """Show status of all processes"""
        status = self.process_manager.get_status()
        
        print("\n" + "=" * 70)
        print("FISHER PROTOCOL - GO FILES STATUS")
        print("=" * 70)
        
        if not status:
            print("No processes running")
            return
        
        for name, info in status.items():
            running = "🟢 RUNNING" if info['running'] else "🔴 STOPPED"
            uptime = f"{info['uptime']:.0f}s" if info['running'] else "N/A"
            print(f"\n📦 {name}:")
            print(f"   Status: {running}")
            print(f"   PID: {info['pid']}")
            print(f"   Uptime: {uptime}")
            if info['port']:
                print(f"   Port: {info['port']}")
            print(f"   Log: {info['log_file']}")
        
        # Show file status
        print("\n" + "-" * 70)
        print("GO FILES STATUS:")
        print("-" * 70)
        file_status = self.file_manager.check_files_exist()
        for filename, exists in file_status.items():
            status = "✅" if exists else "❌"
            print(f"   {status} {filename}")
        
        print("=" * 70)
    
    def show_logs(self, name: str, lines: int = 20):
        """Show logs for a process"""
        logs = self.process_manager.get_logs(name, lines)
        
        print(f"\n📋 Logs for {name} (last {len(logs)} lines):")
        print("-" * 60)
        for line in logs:
            print(line.rstrip())
        print("-" * 60)
    
    def cleanup(self):
        """Cleanup on exit"""
        self.running = False
        self.stop_all()
    
    def signal_handler(self, signum, frame):
        """Handle signals"""
        self.logger.info(f"Received signal {signum}")
        self.cleanup()
        sys.exit(0)

# ======================================================
# COMMAND LINE INTERFACE
# ======================================================

class CLI:
    """Command line interface"""
    
    def __init__(self):
        self.launcher = FisherGoLauncher()
        self.commands = {
            'start': self.cmd_start,
            'stop': self.cmd_stop,
            'restart': self.cmd_restart,
            'status': self.cmd_status,
            'logs': self.cmd_logs,
            'build': self.cmd_build,
            'config': self.cmd_config,
            'files': self.cmd_files,
            'help': self.cmd_help
        }
    
    def cmd_start(self, args):
        """Start all components"""
        if self.launcher.start_all():
            print("\n✅ Fisher Protocol is running!")
            print(f"API: http://localhost:{self.launcher.config.api_port}")
            print(f"RPC: http://localhost:{self.launcher.config.rpc_port}")
            print(f"P2P: {self.launcher.config.p2p_port}")
            print(f"WebSocket: ws://localhost:{self.launcher.config.ws_port}")
            print("\nPress Ctrl+C to stop")
            
            # Keep running
            try:
                while True:
                    time.sleep(1)
            except KeyboardInterrupt:
                self.launcher.stop_all()
        else:
            print("❌ Failed to start components")
    
    def cmd_stop(self, args):
        """Stop all components"""
        self.launcher.stop_all()
    
    def cmd_restart(self, args):
        """Restart all components"""
        self.launcher.stop_all()
        time.sleep(2)
        self.launcher.start_all()
    
    def cmd_status(self, args):
        """Show status"""
        self.launcher.show_status()
    
    def cmd_logs(self, args):
        """Show logs"""
        if len(args) > 0:
            self.launcher.show_logs(args[0])
        else:
            print("Usage: python run_all_go_files.py logs <process_name>")
            print("\nAvailable processes:")
            status = self.launcher.process_manager.get_status()
            for name in status.keys():
                print(f"  - {name}")
    
    def cmd_build(self, args):
        """Build Go files"""
        self.launcher.build_all_go_files()
    
    def cmd_config(self, args):
        """Show config"""
        print(json.dumps(self.launcher.config.to_dict(), indent=2))
    
    def cmd_files(self, args):
        """Show Go files status"""
        file_status = self.launcher.file_manager.check_files_exist()
        print("\nGo Files Status:")
        print("-" * 50)
        for filename, exists in file_status.items():
            status = "✅" if exists else "❌"
            print(f"  {status} {filename}")
    
    def cmd_help(self, args):
        """Show help"""
        self.show_help()
    
    def show_help(self):
        """Show help message"""
        print("""
╔══════════════════════════════════════════════════════════════════════╗
║              FISHER PROTOCOL - GO FILES LAUNCHER                     ║
╠══════════════════════════════════════════════════════════════════════╣
║ Commands:                                                            ║
║   start           Start all components                               ║
║   stop            Stop all components                                ║
║   restart         Restart all components                             ║
║   status          Show process status                                ║
║   logs <name>     Show logs for a process                            ║
║   build           Build all Go files                                 ║
║   config          Show configuration                                 ║
║   files           Show Go files status                               ║
║   help            Show this help                                     ║
╠══════════════════════════════════════════════════════════════════════╣
║ Go Files:                                                            ║
║   main.go, blockchain.go, miner.go, p2p.go, transaction.go, etc.    ║
╠══════════════════════════════════════════════════════════════════════╣
║ Examples:                                                            ║
║   python run_all_go_files.py start                                   ║
║   python run_all_go_files.py status                                  ║
║   python run_all_go_files.py logs main-node                          ║
║   python run_all_go_files.py restart                                 ║
╚══════════════════════════════════════════════════════════════════════╝
""")
    
    def run(self):
        """Run CLI"""
        if len(sys.argv) < 2:
            self.show_help()
            return
        
        cmd = sys.argv[1]
        args = sys.argv[2:]
        
        if cmd in self.commands:
            self.commands[cmd](args)
        else:
            print(f"Unknown command: {cmd}")
            self.show_help()

# ======================================================
# MAIN ENTRY POINT
# ======================================================

def main():
    """Main entry point"""
    print("""
╔══════════════════════════════════════════════════════════════════════╗
║                                                                      ║
║   ███████╗██╗███████╗██╗  ██╗███████╗██████╗                        ║
║   ██╔════╝██║██╔════╝██║  ██║██╔════╝██╔══██╗                       ║
║   █████╗  ██║███████╗███████║█████╗  ██████╔╝                       ║
║   ██╔══╝  ██║╚════██║██╔══██║██╔══╝  ██╔══██╗                       ║
║   ██║     ██║███████║██║  ██║███████╗██║  ██║                       ║
║   ╚═╝     ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝                       ║
║                                                                      ║
║   ██████╗ ██████╗  ██████╗ ████████╗ ██████╗  ██████╗ ██████╗ ██╗   ║
║   ██╔══██╗██╔══██╗██╔═══██╗╚══██╔══╝██╔═══██╗██╔═══██╗██╔══██╗██║   ║
║   ██████╔╝██████╔╝██║   ██║   ██║   ██║   ██║██║   ██║██████╔╝██║   ║
║   ██╔═══╝ ██╔══██╗██║   ██║   ██║   ██║   ██║██║   ██║██╔══██╗██║   ║
║   ██║     ██║  ██║╚██████╔╝   ██║   ╚██████╔╝╚██████╔╝██║  ██║███████╗
║   ╚═╝     ╚═╝  ╚═╝ ╚═════╝    ╚═╝    ╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚══════╝
║                                                                      ║
║                    GO FILES LAUNCHER - v3.0.0                        ║
║                                                                      ║
╚══════════════════════════════════════════════════════════════════════╝
    """)
    
    cli = CLI()
    cli.run()

if __name__ == "__main__":
    main()
