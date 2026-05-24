# 股票盯盘系统 (Stock Monitor)

A股实时行情监控 + 技术指标预警系统，基于 Go + React 技术栈。

## 功能特性

- **实时行情看板**：WebSocket 实时推送，3秒刷新
- **自选股管理**：分组管理，动态添加/删除
- **预警引擎**：7种预警规则，可配置开关和阈值
- **技术指标**：MA / MACD / KDJ / RSI / BOLL 全覆盖
- **资金流向**：主力资金监控
- **轻量部署**：SQLite 存储，单二进制运行
- **数据自清理**：自动清理过期行情和预警历史，可配置保留天数
- **WebSocket 心跳**：服务端 ping/pong 探活 + 客户端指数退避自动重连

## 快速开始

### 环境要求

- Go 1.22+
- Node.js 18+（前端开发）

### 1. 安装依赖

```bash
# 后端
go mod tidy

# 前端
cd web && npm install && cd ..
```

### 2. 配置自选股

编辑 `config/watchlist.yaml`：

```yaml
items:
  - code: "600519"
    name: "贵州茅台"
    alerts: ["price_change", "volume_surge", "ma_cross"]

  - code: "000858"
    name: "五粮液"
    alerts: ["price_change", "volume_surge"]
```

### 3. 构建 & 启动

```bash
# 构建
make build

# 启动后端
make run

# 启动前端（新终端）
cd web && npm run dev
```

访问 http://localhost:5173

## 预警规则

| 规则 | 说明 | 默认阈值 |
|------|------|----------|
| `price_change` | 涨跌幅预警 | ±5% |
| `volume_surge` | 量比异动 | 2倍 |
| `ma_cross` | 均线金叉/死叉 | 5日/20日 |
| `macd` | MACD 金叉/死叉 | 12/26/9 |
| `kdj_cross` | KDJ 金叉/死叉 | 9周期 |
| `rsi` | RSI 超买超卖 | 70/30 |
| `boll_break` | 布林带突破 | 20周期/2倍标准差 |

## 项目结构

```
stock-monitor/
├── cmd/server/          # 程序入口
├── domain/              # 领域层（模型 + 接口定义）
├── service/             # 业务层（技术指标计算 + 预警引擎）
├── infra/               # 基础设施层
│   ├── collector/       #   东方财富行情采集
│   └── store/           #   SQLite 持久化
├── api/                 # HTTP API + WebSocket
├── config/              # 配置文件
├── web/                 # React 前端（Ant Design + ECharts）
└── internal/logger/     # 结构化日志（zerolog）
```

## 配置说明

### 主配置 `config/config.yaml`

```yaml
server:
  port: 8080
  mode: debug          # debug / release

data:
  provider: eastmoney  # 数据源
  interval: 3          # 轮询间隔（秒）
  batch_size: 50       # 批量查询大小
  cleanup_days: 7      # 数据保留天数，0 = 不清理

alert:
  price_change:
    enabled: true
    threshold: 5.0     # 涨跌幅阈值（%）
  volume_surge:
    enabled: true
    ratio: 2.0         # 量比阈值
  ma_cross:
    enabled: true
    fast: 5            # 快线周期
    slow: 20           # 慢线周期
  macd:
    enabled: true
    fast: 12
    slow: 26
    signal: 9
  kdj_cross:
    enabled: true
    period: 9
  rsi:
    enabled: true
    period: 14
    overbuy: 70        # 超买线
    oversell: 30       # 超卖线
  boll_break:
    enabled: true
    period: 20
    std_dev: 2         # 标准差倍数
```

### 自选股配置 `config/watchlist.yaml`

每只股票可单独指定启用的预警规则，未配置则默认启用 `price_change`。

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/quotes` | 获取所有自选股行情 |
| GET | `/api/v1/quotes/:code` | 获取单只股票行情 |
| GET | `/api/v1/alerts` | 获取预警历史（支持 `?code=&limit=`） |
| GET | `/api/v1/status` | 系统状态 |
| GET | `/ws` | WebSocket 实时推送 |
| GET | `/health` | 健康检查 |

### WebSocket 协议

连接 `ws://host/ws`，服务端推送 JSON 消息：

```json
{ "type": "quotes", "data": [ ... ] }
{ "type": "alerts", "data": [ ... ] }
```

客户端可发送 `{ "type": "ping" }` 探活，服务端回复 `{ "type": "pong" }`。服务端同时每 30 秒主动发 WebSocket ping，客户端断线后自动指数退避重连（1s → 2s → 4s → ... → 30s）。

## 开发

```bash
make build     # 构建
make test      # 测试
make lint      # Lint 检查
make clean     # 清理构建产物
make dev       # lint + test + build 一键检查
```

## 数据源

使用东方财富免费行情接口，无需注册，无需 API Key。

> **注意**：非官方接口，请求频率建议不超过 3 次/秒，数据延迟约 3 秒。

## License

[MIT](LICENSE)
