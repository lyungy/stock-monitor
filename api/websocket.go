package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"stock-monitor/domain"
	"stock-monitor/internal/logger"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// 心跳配置
const (
	pingInterval = 30 * time.Second // ping 间隔
	pongWait     = 35 * time.Second // 等待 pong 的超时时间
)

// WSManager WebSocket连接管理
type WSManager struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]bool
}

// NewWSManager 创建WebSocket管理器
func NewWSManager() *WSManager {
	return &WSManager{
		clients: make(map[*websocket.Conn]bool),
	}
}

// Handle 处理WebSocket连接（含心跳机制）
func (m *WSManager) Handle(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Get().Error().Err(err).Msg("WebSocket升级失败")
		return
	}

	m.mu.Lock()
	m.clients[conn] = true
	m.mu.Unlock()

	logger.Get().Info().Str("remote", r.RemoteAddr).Msg("WebSocket客户端连接")

	// 设置 pong 读取超时
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// 读取循环：处理客户端消息（包括 pong 响应）和断开检测
	go func() {
		defer m.removeClient(conn)
		for {
			msgType, msg, err := conn.ReadMessage()
			if err != nil {
				logger.Get().Info().Str("remote", r.RemoteAddr).Err(err).Msg("WebSocket客户端断开")
				return
			}
			// 处理客户端 ping 消息，回复 pong
			if msgType == websocket.TextMessage {
				var inner struct {
					Type string `json:"type"`
				}
				if json.Unmarshal(msg, &inner) == nil && inner.Type == "ping" {
					resp, _ := json.Marshal(map[string]string{"type": "pong"})
					conn.WriteMessage(websocket.TextMessage, resp)
				}
			}
		}
	}()

	// ping 定时器：服务端主动发 ping 探测客户端存活
	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		for range ticker.C {
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}()
}

// Broadcast 广播行情数据给所有连接的客户端
func (m *WSManager) Broadcast(quotes []domain.StockQuote) {
	m.mu.RLock()
	clients := make([]*websocket.Conn, 0, len(m.clients))
	for conn := range m.clients {
		clients = append(clients, conn)
	}
	m.mu.RUnlock()

	msg := map[string]interface{}{
		"type": "quotes",
		"data": quotes,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for _, conn := range clients {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			m.removeClient(conn)
		}
	}
}

// BroadcastAlert 广播预警事件
func (m *WSManager) BroadcastAlert(alerts []domain.Alert) {
	m.mu.RLock()
	clients := make([]*websocket.Conn, 0, len(m.clients))
	for conn := range m.clients {
		clients = append(clients, conn)
	}
	m.mu.RUnlock()

	msg := map[string]interface{}{
		"type": "alerts",
		"data": alerts,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for _, conn := range clients {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			m.removeClient(conn)
		}
	}
}

func (m *WSManager) removeClient(conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.clients[conn]; ok {
		delete(m.clients, conn)
		conn.Close()
	}
}

// ClientCount 当前连接数
func (m *WSManager) ClientCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}
