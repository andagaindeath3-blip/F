package network

import (
    "bytes"
    "encoding/binary"
    "fmt"
    "net"
    "sync"
    "time"

    "fisher-blockchain/internal/blockchain"
    "fisher-blockchain/config"
)

// MessageType - тип сообщения в P2P сети
type MessageType uint32

const (
    MsgVersion MessageType = iota
    MsgVerAck
    MsgGetAddr
    MsgAddr
    MsgGetBlocks
    MsgInv
    MsgGetData
    MsgBlock
    MsgTx
    MsgPing
    MsgPong
)

// Message - структура сообщения
type Message struct {
    Type    MessageType
    Payload []byte
}

// Peer - информация о пире
type Peer struct {
    Conn        net.Conn
    Version     uint32
    Services    uint64
    Timestamp   int64
    AddrYou     []byte
    AddrMe      []byte
    Nonce       uint64
    UserAgent   string
    Height      uint64
    LastSeen    time.Time
}

// P2PServer - P2P сервер
type P2PServer struct {
    config      *config.Config
    chain       *blockchain.Blockchain
    peers       map[string]*Peer
    peerMutex   sync.RWMutex
    listenAddr  string
    listenPort  int
    running     bool
}

// NewServer создает новый P2P сервер
func NewServer(cfg *config.Config, chain *blockchain.Blockchain) (*P2PServer, error) {
    return &P2PServer{
        config:     cfg,
        chain:      chain,
        peers:      make(map[string]*Peer),
        listenAddr: "0.0.0.0",
        listenPort: cfg.P2PPort,
        running:    false,
    }, nil
}

// Start запускает P2P сервер
func (s *P2PServer) Start() {
    s.running = true
    
    listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", s.listenAddr, s.listenPort))
    if err != nil {
        fmt.Printf("Ошибка запуска P2P сервера: %v\n", err)
        return
    }
    
    fmt.Printf("P2P сервер запущен на порту %d\n", s.listenPort)
    
    go s.acceptConnections(listener)
}

// acceptConnections принимает входящие соединения
func (s *P2PServer) acceptConnections(listener net.Listener) {
    for s.running {
        conn, err := listener.Accept()
        if err != nil {
            continue
        }
        
        go s.handleConnection(conn)
    }
}

// handleConnection обрабатывает соединение с пиром
func (s *P2PServer) handleConnection(conn net.Conn) {
    defer conn.Close()
    
    // Здесь будет логика обработки пира
}

// BroadcastBlock рассылает блок всем пирам
func (s *P2PServer) BroadcastBlock(block *blockchain.Block) {
    // Здесь будет логика рассылки
}

// Stop останавливает P2P сервер
func (s *P2PServer) Stop() {
    s.running = false
    
    s.peerMutex.Lock()
    for _, peer := range s.peers {
        peer.Conn.Close()
    }
    s.peerMutex.Unlock()
}
