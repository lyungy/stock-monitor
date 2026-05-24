import { useState, useEffect, useRef } from 'react'
import { Table, Card, Row, Col, Statistic, Tag, Space, Typography } from 'antd'
import { ArrowUpOutlined, ArrowDownOutlined, WifiOutlined, DisconnectOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import ReactECharts from 'echarts-for-react'

const { Title } = Typography

interface StockQuote {
  code: string
  name: string
  price: number
  open: number
  high: number
  low: number
  close: number
  change: number
  change_pct: number
  volume: number
  amount: number
  turnover: number
  pe: number
  total_mv: number
  circ_mv: number
  time: string
}

interface Alert {
  id: number
  code: string
  name: string
  rule: string
  message: string
  level: string
  triggered: string
}

function Dashboard() {
  const [quotes, setQuotes] = useState<StockQuote[]>([])
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const retryCountRef = useRef(0)
  const heartbeatRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const pongTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  // WebSocket连接（含指数退避重连 + 心跳）
  useEffect(() => {
    const MAX_RETRY_DELAY = 30000 // 最大重连间隔 30s
    const HEARTBEAT_INTERVAL = 25000 // 心跳间隔 25s
    const PONG_TIMEOUT = 5000 // pong 超时 5s

    const clearTimers = () => {
      if (heartbeatRef.current) {
        clearInterval(heartbeatRef.current)
        heartbeatRef.current = null
      }
      if (pongTimeoutRef.current) {
        clearTimeout(pongTimeoutRef.current)
        pongTimeoutRef.current = null
      }
    }

    const startHeartbeat = (ws: WebSocket) => {
      clearTimers()
      heartbeatRef.current = setInterval(() => {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: 'ping' }))
          // 等待 pong，超时则认为连接断开
          pongTimeoutRef.current = setTimeout(() => {
            console.warn('Pong timeout, closing connection')
            ws.close()
          }, PONG_TIMEOUT)
        }
      }, HEARTBEAT_INTERVAL)
    }

    const connect = () => {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//${window.location.host}/ws`
      
      const ws = new WebSocket(wsUrl)
      wsRef.current = ws

      ws.onopen = () => {
        setConnected(true)
        retryCountRef.current = 0 // 连接成功，重置重试计数
        console.log('WebSocket connected')
        startHeartbeat(ws)
      }

      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data)
          if (data.type === 'pong') {
            // 收到 pong，清除超时定时器
            if (pongTimeoutRef.current) {
              clearTimeout(pongTimeoutRef.current)
              pongTimeoutRef.current = null
            }
          } else if (data.type === 'quotes') {
            setQuotes(data.data || [])
          } else if (data.type === 'alerts') {
            setAlerts(prev => [...(data.data || []), ...prev].slice(0, 50))
          }
        } catch (e) {
          console.error('Parse error:', e)
        }
      }

      ws.onclose = () => {
        setConnected(false)
        clearTimers()
        console.log('WebSocket disconnected')
        // 指数退避重连
        const delay = Math.min(1000 * Math.pow(2, retryCountRef.current), MAX_RETRY_DELAY)
        retryCountRef.current++
        console.log(`Reconnecting in ${delay / 1000}s (attempt ${retryCountRef.current})`)
        setTimeout(connect, delay)
      }

      ws.onerror = (err) => {
        console.error('WebSocket error:', err)
        ws.close()
      }
    }

    connect()

    return () => {
      clearTimers()
      // 组件卸载时不再重连，标记一个 flag
      retryCountRef.current = Infinity
      wsRef.current?.close()
    }
  }, [])

  // 初始加载
  useEffect(() => {
    fetch('/api/v1/quotes')
      .then(res => res.json())
      .then(data => {
        if (data.code === 0) {
          setQuotes(data.data || [])
        }
      })
      .catch(console.error)

    fetch('/api/v1/alerts?limit=20')
      .then(res => res.json())
      .then(data => {
        if (data.code === 0) {
          setAlerts(data.data || [])
        }
      })
      .catch(console.error)
  }, [])

  const columns: ColumnsType<StockQuote> = [
    {
      title: '代码',
      dataIndex: 'code',
      key: 'code',
      width: 100,
    },
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      width: 120,
    },
    {
      title: '现价',
      dataIndex: 'price',
      key: 'price',
      width: 100,
      render: (price: number) => price?.toFixed(2) || '-',
    },
    {
      title: '涨跌%',
      dataIndex: 'change_pct',
      key: 'change_pct',
      width: 100,
      sorter: (a, b) => a.change_pct - b.change_pct,
      render: (pct: number) => (
        <span style={{ color: pct >= 0 ? '#f5222d' : '#52c41a', fontWeight: 'bold' }}>
          {pct >= 0 ? '+' : ''}{pct?.toFixed(2) || '0.00'}%
        </span>
      ),
    },
    {
      title: '涨跌额',
      dataIndex: 'change',
      key: 'change',
      width: 100,
      render: (change: number) => (
        <span style={{ color: change >= 0 ? '#f5222d' : '#52c41a' }}>
          {change >= 0 ? '+' : ''}{change?.toFixed(2) || '0.00'}
        </span>
      ),
    },
    {
      title: '成交量(手)',
      dataIndex: 'volume',
      key: 'volume',
      width: 120,
      render: (v: number) => v ? (v / 10000).toFixed(1) + '万' : '-',
    },
    {
      title: '成交额',
      dataIndex: 'amount',
      key: 'amount',
      width: 120,
      render: (a: number) => a ? (a / 100000000).toFixed(2) + '亿' : '-',
    },
    {
      title: '换手率',
      dataIndex: 'turnover',
      key: 'turnover',
      width: 80,
      render: (t: number) => t ? t.toFixed(2) + '%' : '-',
    },
    {
      title: '振幅',
      key: 'amplitude',
      width: 80,
      render: (_, record) => {
        if (record.close === 0) return '-'
        const amplitude = ((record.high - record.low) / record.close * 100)
        return amplitude.toFixed(2) + '%'
      },
    },
  ]

  // 统计数据
  const upCount = quotes.filter(q => q.change_pct > 0).length
  const downCount = quotes.filter(q => q.change_pct < 0).length
  const flatCount = quotes.filter(q => q.change_pct === 0).length
  const totalAmount = quotes.reduce((sum, q) => sum + (q.amount || 0), 0)

  return (
    <div>
      {/* 状态栏 */}
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="连接状态"
              value={connected ? '已连接' : '断开'}
              valueStyle={{ color: connected ? '#52c41a' : '#f5222d' }}
              prefix={connected ? <WifiOutlined /> : <DisconnectOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="上涨"
              value={upCount}
              valueStyle={{ color: '#f5222d' }}
              prefix={<ArrowUpOutlined />}
              suffix={`/ ${quotes.length}`}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="下跌"
              value={downCount}
              valueStyle={{ color: '#52c41a' }}
              prefix={<ArrowDownOutlined />}
              suffix={`/ ${quotes.length}`}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="总成交额"
              value={totalAmount / 100000000}
              precision={2}
              suffix="亿"
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={16}>
        {/* 行情表格 */}
        <Col span={16}>
          <Card title="实时行情" size="small">
            <Table
              columns={columns}
              dataSource={quotes}
              rowKey="code"
              pagination={false}
              size="small"
              scroll={{ y: 400 }}
              rowClassName={(record) => 
                record.change_pct > 0 ? 'row-up' : 
                record.change_pct < 0 ? 'row-down' : ''
              }
            />
          </Card>
        </Col>

        {/* 预警列表 */}
        <Col span={8}>
          <Card title="最新预警" size="small">
            <div style={{ maxHeight: 460, overflow: 'auto' }}>
              {alerts.length === 0 ? (
                <div style={{ textAlign: 'center', color: '#999', padding: 40 }}>
                  暂无预警
                </div>
              ) : (
                alerts.map((alert, index) => (
                  <div 
                    key={alert.id || index}
                    style={{ 
                      padding: '8px 12px', 
                      borderBottom: '1px solid #f0f0f0',
                      backgroundColor: alert.level === 'critical' ? '#fff2e8' : 
                                       alert.level === 'warning' ? '#fffbe6' : '#f6ffed',
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                      <Tag color={alert.level === 'critical' ? 'red' : alert.level === 'warning' ? 'orange' : 'green'}>
                        {alert.rule}
                      </Tag>
                      <span style={{ color: '#999', fontSize: 12 }}>
                        {new Date(alert.triggered).toLocaleTimeString()}
                      </span>
                    </div>
                    <div style={{ fontSize: 13 }}>{alert.message}</div>
                  </div>
                ))
              )}
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default Dashboard
