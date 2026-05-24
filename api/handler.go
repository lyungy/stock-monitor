// Package api HTTP API层
package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"stock-monitor/service"
)

// Handler API请求处理
type Handler struct {
	monitor *service.Monitor
}

// NewHandler 创建API处理
func NewHandler(monitor *service.Monitor) *Handler {
	return &Handler{monitor: monitor}
}

// GetQuotes 获取最新行情
func (h *Handler) GetQuotes(c *gin.Context) {
	quotes := h.monitor.GetLatest()
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    quotes,
	})
}

// GetStockQuote 获取单只股票行情
func (h *Handler) GetStockQuote(c *gin.Context) {
	code := c.Param("code")
	quote, ok := h.monitor.GetStockLatest(code)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "股票不存在",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    quote,
	})
}

// GetAlerts 获取预警历史
func (h *Handler) GetAlerts(c *gin.Context) {
	code := c.Query("code")
	limitStr := c.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 50
	}

	alerts, err := h.monitor.GetAlertHistory(code, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    alerts,
	})
}

// GetStatus 获取系统状态
func (h *Handler) GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"running": h.monitor.IsRunning(),
			"stocks":  len(h.monitor.GetLatest()),
		},
	})
}
