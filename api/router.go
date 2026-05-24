package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"stock-monitor/config"
	"stock-monitor/domain"
	"stock-monitor/internal/logger"
	"stock-monitor/service"
)

// Router 路由管理
type Router struct {
	engine  *gin.Engine
	handler *Handler
	ws      *WSManager
	cfg     *config.Config
}

// NewRouter 创建路由
func NewRouter(monitor *service.Monitor, cfg *config.Config) *Router {
	gin.SetMode(cfg.Server.Mode)

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(corsMiddleware())
	engine.Use(loggerMiddleware())

	handler := NewHandler(monitor)
	ws := NewWSManager()

	r := &Router{
		engine:  engine,
		handler: handler,
		ws:      ws,
		cfg:     cfg,
	}

	r.setupRoutes()

	// 注册行情广播
	monitor.OnQuoteUpdate(func(quotes []domain.StockQuote) {
		ws.Broadcast(quotes)
	})

	return r
}

func (r *Router) setupRoutes() {
	// 静态文件（前端）
	r.engine.Static("/static", "./web/dist")
	r.engine.StaticFile("/", "./web/dist/index.html")

	// API v1
	v1 := r.engine.Group("/api/v1")
	{
		v1.GET("/quotes", r.handler.GetQuotes)
		v1.GET("/quotes/:code", r.handler.GetStockQuote)
		v1.GET("/alerts", r.handler.GetAlerts)
		v1.GET("/status", r.handler.GetStatus)
	}

	// WebSocket
	r.engine.GET("/ws", func(c *gin.Context) {
		r.ws.Handle(c.Writer, c.Request)
	})

	// 健康检查
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

// Run 启动HTTP服务
func (r *Router) Run() error {
	addr := fmt.Sprintf(":%d", r.cfg.Server.Port)
	logger.Get().Info().Str("addr", addr).Msg("HTTP服务启动")
	return r.engine.Run(addr)
}

// GetWSManager 获取WebSocket管理器
func (r *Router) GetWSManager() *WSManager {
	return r.ws
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Get().Debug().
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status", c.Writer.Status()).
			Msg("HTTP请求")
		c.Next()
	}
}
