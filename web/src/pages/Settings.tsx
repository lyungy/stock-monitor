import { Card, Form, InputNumber, Switch, Button, Space, message, Divider, Typography } from 'antd'
import { SaveOutlined } from '@ant-design/icons'

const { Title, Text } = Typography

function Settings() {
  const [form] = Form.useForm()

  const onFinish = (values: any) => {
    console.log('Settings:', values)
    message.success('设置已保存')
  }

  return (
    <div>
      <Card title="预警阈值设置" style={{ marginBottom: 24 }}>
        <Form
          form={form}
          layout="vertical"
          initialValues={{
            price_change_threshold: 5.0,
            volume_surge_ratio: 2.0,
            ma_cross_fast: 5,
            ma_cross_slow: 20,
            macd_fast: 12,
            macd_slow: 26,
            macd_signal: 9,
            kdj_period: 9,
            rsi_period: 14,
            rsi_overbuy: 70,
            rsi_oversell: 30,
            boll_period: 20,
            boll_std_dev: 2,
          }}
          onFinish={onFinish}
        >
          <Title level={5}>价格类预警</Title>
          <Space size="large">
            <Form.Item label="涨跌幅阈值(%)" name="price_change_threshold">
              <InputNumber min={0.1} max={20} step={0.5} addonAfter="%" />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>成交量预警</Title>
          <Space size="large">
            <Form.Item label="量比阈值" name="volume_surge_ratio">
              <InputNumber min={1} max={10} step={0.5} />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>均线交叉</Title>
          <Space size="large">
            <Form.Item label="快线周期" name="ma_cross_fast">
              <InputNumber min={2} max={60} />
            </Form.Item>
            <Form.Item label="慢线周期" name="ma_cross_slow">
              <InputNumber min={5} max={120} />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>MACD</Title>
          <Space size="large">
            <Form.Item label="快线" name="macd_fast">
              <InputNumber min={5} max={30} />
            </Form.Item>
            <Form.Item label="慢线" name="macd_slow">
              <InputNumber min={10} max={60} />
            </Form.Item>
            <Form.Item label="信号线" name="macd_signal">
              <InputNumber min={3} max={20} />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>KDJ</Title>
          <Space size="large">
            <Form.Item label="周期" name="kdj_period">
              <InputNumber min={5} max={30} />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>RSI</Title>
          <Space size="large">
            <Form.Item label="周期" name="rsi_period">
              <InputNumber min={5} max={30} />
            </Form.Item>
            <Form.Item label="超买线" name="rsi_overbuy">
              <InputNumber min={60} max={90} />
            </Form.Item>
            <Form.Item label="超卖线" name="rsi_oversell">
              <InputNumber min={10} max={40} />
            </Form.Item>
          </Space>

          <Divider />

          <Title level={5}>布林带</Title>
          <Space size="large">
            <Form.Item label="周期" name="boll_period">
              <InputNumber min={10} max={50} />
            </Form.Item>
            <Form.Item label="标准差倍数" name="boll_std_dev">
              <InputNumber min={1} max={4} step={0.5} />
            </Form.Item>
          </Space>

          <Divider />

          <Form.Item>
            <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
              保存设置
            </Button>
          </Form.Item>
        </Form>
      </Card>

      <Card title="系统信息">
        <Space direction="vertical">
          <Text>数据源：东方财富（免费）</Text>
          <Text>刷新频率：3秒</Text>
          <Text>存储：SQLite</Text>
          <Text>版本：v1.0.0</Text>
        </Space>
      </Card>
    </div>
  )
}

export default Settings
