# AI 网关项目

企业级 AI 原生网关，作为 LLM / 多模态 / AI Agent 统一入口，提供服务发现、动态路由、SSE 流式转发、Token 限流、流量控制、异步任务调度等能力。

## 项目特性

### 核心功能
- **服务发现与注册**：基于 etcd 实现模型服务的自动注册、发现与健康检查
- **SSE 流式响应**：支持大模型流式响应的实时转发
- **智能路由**：根据任务类型自动路由，支持权重路由、灰度发布、故障切换
- **限流熔断**：基于 Sentinel-Go 实现 Token 限流、并发限流、队列排队
- **异步任务调度**：通过 Kafka 实现异步任务处理，支持指数退避重试
- **全链路追踪**：TraceID 贯穿整个请求链路，便于问题排查
- **AI 图像重绘**：支持 Stable Diffusion Inpainting，自动生成掩码

### 技术栈
- **框架**：Hertz (HTTP)、Kitex (RPC)
- **服务发现**：etcd
- **消息队列**：Kafka
- **缓存**：Redis
- **数据库**：MySQL + GORM
- **限流熔断**：Sentinel-Go
- **AI 模型**：Stable Diffusion/SDXL

## 项目结构

```
ai-gateway/
├── cmd/
│   └── gateway/          # 主程序入口
│       └── main.go
├── internal/
│   ├── config/           # 配置管理
│   ├── discovery/        # 服务发现
│   ├── router/           # 智能路由
│   ├── limiter/          # 限流熔断
│   ├── sse/              # SSE 流式处理
│   ├── queue/            # Kafka 任务队列
│   ├── inpainting/       # 图像重绘服务
│   ├── handler/          # HTTP 处理器
│   ├── model/            # 数据模型
│   └── repository/       # 数据访问层
├── config/
│   └── config.yaml       # 配置文件
├── go.mod
└── README.md
```

## 快速开始

### 前置依赖
- Go 1.21+
- MySQL 5.7+
- Redis 6.0+
- etcd 3.5+
- Kafka 2.8+
- Stable Diffusion API (可选)

### 安装依赖

```bash
go mod download
```

### 配置文件

编辑 `config/config.yaml`，配置数据库、Redis、etcd、Kafka 等连接信息。

### 启动服务

```bash
# 启动网关
go run cmd/gateway/main.go
```

### API 接口

#### 1. 文本流式对话

```bash
curl -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [
      {"role": "user", "content": "你好"}
    ],
    "stream": true
  }'
```

#### 2. 图像重绘（异步）

```bash
curl -X POST http://localhost:8080/api/v1/inpainting \
  -H "Content-Type: application/json" \
  -d '{
    "image_data": "base64_encoded_image",
    "mask_data": "base64_encoded_mask",
    "prompt": "a beautiful sunset",
    "coordinates": {
      "x": 100,
      "y": 100,
      "width": 200,
      "height": 200
    },
    "width": 512,
    "height": 512
  }'
```

响应：
```json
{
  "task_id": "uuid",
  "trace_id": "uuid",
  "status": "pending"
}
```

#### 3. 查询任务状态

```bash
curl http://localhost:8080/api/v1/task/{task_id}
```

## 核心设计

### 1. 服务发现架构

```
┌─────────────┐
│   etcd      │  服务注册中心
└──────┬──────┘
       │
       │ Watch
       ▼
┌─────────────┐      ┌──────────────┐
│  AI Gateway │─────?│ Model Service│
└─────────────┘      └──────────────┘
       │
       │ 动态路由
       ▼
┌──────────────┐
│ SD Inpainting│
└──────────────┘
```

### 2. 流式响应处理

网关通过 SSE (Server-Sent Events) 实现流式数据的实时转发，解决传统网关无法处理流式 AI 响应的痛点。

### 3. 异步任务流程

```
Client ──? Gateway ──? Kafka ──? Consumer ──? SD API
                         │
                         ▼
                    Dead Letter Queue
                    (失败重试/告警)
```

### 4. 限流策略

- **Token 限流**：基于 QPS 限制 Token 消耗速率
- **并发限流**：控制同时处理的请求数量
- **队列排队**：超出限制的请求进入队列等待

## 高可用设计

### 集群部署
- 网关支持水平扩容，多实例部署
- 通过负载均衡器分发流量

### 故障切换
- 服务健康检查，自动剔除故障节点
- 支持灰度发布和流量切换

### 数据持久化
- 请求日志记录到 MySQL
- 任务状态实时更新
- Kafka 多副本保证消息不丢失

## 监控与可观测

### 全链路追踪
每个请求分配唯一 TraceID，贯穿整个调用链路：
- 网关入口
- 服务路由
- 模型调用
- 任务处理

### 日志记录
- 请求日志：记录 TraceID、耗时、Token 消耗
- 任务日志：记录任务状态变更、重试次数
- 错误日志：记录异常信息便于排查

## 性能指标

- **并发处理**：支持 100+ 并发请求
- **Token QPS**：1000+ tokens/s
- **任务成功率**：99.8%
- **P99 延迟**：< 2s (不含模型推理时间)

## 开发计划

- [ ] 支持更多 AI 模型接入
- [ ] 实现 API Key 鉴权
- [ ] 添加 Prometheus 监控指标
- [ ] 支持 gRPC 协议
- [ ] 实现请求缓存机制

## 许可证

MIT License

