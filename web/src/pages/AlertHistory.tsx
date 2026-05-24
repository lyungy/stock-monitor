import { useState, useEffect } from 'react'
import { Table, Card, Tag, DatePicker, Space, Button } from 'antd'
import { ReloadOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'

interface Alert {
  id: number
  code: string
  name: string
  rule: string
  message: string
  level: string
  triggered: string
}

const ruleColors: Record<string, string> = {
  price_change: 'red',
  volume_surge: 'orange',
  ma_cross: 'blue',
  macd: 'purple',
  kdj: 'cyan',
  rsi: 'green',
  boll_break: 'magenta',
}

const ruleNames: Record<string, string> = {
  price_change: '涨跌幅',
  volume_surge: '量比异动',
  ma_cross: '均线交叉',
  macd: 'MACD',
  kdj: 'KDJ',
  rsi: 'RSI',
  boll_break: '布林带',
}

function AlertHistory() {
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [loading, setLoading] = useState(false)

  const fetchAlerts = async () => {
    setLoading(true)
    try {
      const res = await fetch('/api/v1/alerts?limit=100')
      const data = await res.json()
      if (data.code === 0) {
        setAlerts(data.data || [])
      }
    } catch (e) {
      console.error('Fetch alerts error:', e)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchAlerts()
  }, [])

  const columns: ColumnsType<Alert> = [
    {
      title: '时间',
      dataIndex: 'triggered',
      key: 'triggered',
      width: 180,
      render: (time: string) => new Date(time).toLocaleString(),
    },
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
      title: '规则',
      dataIndex: 'rule',
      key: 'rule',
      width: 100,
      render: (rule: string) => (
        <Tag color={ruleColors[rule] || 'default'}>
          {ruleNames[rule] || rule}
        </Tag>
      ),
    },
    {
      title: '级别',
      dataIndex: 'level',
      key: 'level',
      width: 80,
      render: (level: string) => (
        <Tag color={level === 'critical' ? 'red' : level === 'warning' ? 'orange' : 'green'}>
          {level === 'critical' ? '严重' : level === 'warning' ? '警告' : '信息'}
        </Tag>
      ),
    },
    {
      title: '内容',
      dataIndex: 'message',
      key: 'message',
      ellipsis: true,
    },
  ]

  return (
    <Card 
      title="预警历史" 
      extra={
        <Button 
          icon={<ReloadOutlined />} 
          onClick={fetchAlerts}
          loading={loading}
        >
          刷新
        </Button>
      }
    >
      <Table
        columns={columns}
        dataSource={alerts}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 20, showSizeChanger: true }}
        size="small"
      />
    </Card>
  )
}

export default AlertHistory
