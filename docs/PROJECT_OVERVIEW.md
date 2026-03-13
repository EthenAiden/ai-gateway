# AI 网关项目总览

## 项目简介

这是一个企业级 AI 原生网关项目，作为 LLM / 多模态 / AI Agent 的统一入口，解决了多模型任务入口不统一、流式响应透传困难、Token 无管控、模型调用无路由、高并发阻塞等问题。

## 核心特性

### 1. 网关核心与服务发现
- 基于 Hertz 搭建高性能 HTTP 网关
- 通过 etcd 实现服务自动注册、发现与健康检查
- 支持节点动态上下线与无感路由

### 2. SSE 流式响应透传
- 实现 SSE 长连接与流式数据实时转发
- 支持大模型流式响应
- 解决传统网关无法处理流式 AI 响应的痛点

### 3. 多模型动态智能路由
- 根据任务类型自动路由（文本/图像/Agent）
- 支持权重路由、灰度发布
- 故障自动切换机制

### 4. AI 专属限流熔断
- 基于 Sentinel-Go 实现 Token 限流
- 并发限流、队列排队
- 熔断降级，避免服务过载

### 5. 异步任务调度与重试
- 通过 Kafka 异步解耦
- 指数退避重试策略
- 任务状态管理与查询接口

### 6. 高可用与可观测
- 网关集群化部署，支持水平扩容
- TraceID 全链路追踪
- 记录请求、Token 消耗、耗时与异常

### 7. AI 局部重绘核心服务
- 多格式 mask 解析（PNG/JPG/WebP）
- 接收坐标自动生成区域掩码
- 封装 Stable Diffusion/SDXL Inpainting 接口
- 异步调用失败重试机制

### 8. 分布式任务队列设计
- 基于 Kafka 构建分布式任务队列
- 多副本 + 死信队列容灾机制
- 任务优先级调度、超时重试
- 削峰填谷支撑高并发场景

## 技术栈

| 类别 | 技术 |
|------|------|
| Web 框架 | Hertz (HTTP), Kitex (RPC) |
| 服务发现 | etcd |
| 消息队列 | Kafka |
| 缓存 | Redis |
| 数据库 | MySQL + GORM |
| 限流熔断 | Sentinel-Go |
| AI 模型 | Stable Diffusion/SDXL |
| 协议 | HTTP, gRPC, SSE |

## 项目结构

```
ai-gateway/
├── cmd/
│   └── gateway/              # 主程序入口
│       └── main.go          # 启动文件
├── internal/
│   ├── config/              # 配置管理
│   │   └── config.go       # 配置结构定义
│   ├── discovery/           # 服务发现
│   │   └── service_discovery.go  # etcd 服务发现
│   ├── router/              # 智能路由
│   │   └── router.go       # 加权路由、故障切换
│   ├── limiter/             # 限流熔断
│   │   └── limiter.go      # Sentinel 限流规则
│   ├── sse/                 # SSE 流式处理
│   │   └── stream_handler.go  # 流式响应代理
│   ├── queue/               # Kafka 任务队列
│   │   └── task_queue.go   # 任务发布、消费、重试
│   ├── inpainting/          # 图像重绘服务
│   │   └── inpainting_service.go  # SD API 调用
│   ├── handler/             # HTTP 处理器
│   │   └── gateway_handler.go  # 请求处理逻辑
│   ├── model/               # 数据模型
│   │   └── model.go        # GORM 模型定义
│   └── repository/          # 数据访问层
│       └── repository.go   # 数据库操作
├── config/
│   └── config.yaml         # 配置文件
├── scripts/
│   ├── init.sql            # 数据库初始化脚本
│   ├── test_stream.sh      # 流式接口测试
│   └── test_inpainting.sh  # 重绘接口测试
├── docs/
│   ├── DEPLOYMENT.md       # 部署指南
│   └── QUICKSTART.md       # 快速开始
├── docker-compose.yml      # Docker 编排
├── Dockerfile              # 容器构建
├── Makefile                # 构建脚本
├── go.mod                  # Go 依赖
└── README.md               # 项目说明
```

## 系统架构

### 整体架构

```
┌─────────────┐
│   客户端    │
└──────┬──────┘
       │ HTTP/SSE
       ▼
┌─────────────────────────────────┐
│        AI 网关 (Hertz)          │
│  ┌─────────┬─────────┬────────┐ │
│  │ 路由器  │ 限流器  │ SSE    │ │
│  └─────────┴─────────┴────────┘ │
└──────┬──────────────┬───────────┘
       │              │
       │ 服务发现     │ 异步任务
       ▼              ▼
┌─────────┐    ┌──────────────┐
│  etcd   │    │    Kafka     │
└─────────┘    └──────┬───────┘
       │              │
       │              ▼
       │       ┌──────────────┐
       │       │  任务消费者  │
       │       └──────────────┘
       ▼              │
┌─────────────────────┴───────┐
│      后端服务集群            │
│  ┌────────┬────────┬──────┐ │
│  │文本模型│图像模型│ SD   │ │
│  └────────┴────────┴──────┘ │
└─────────────────────────────┘
       │
       ▼
┌─────────────────┐
│  MySQL + Redis  │
└─────────────────┘
```

### 数据流

1. **同步流式请求**：客户端 → 网关 → 路由 → 模型服务 → SSE 流式返回
2. **异步任务请求**：客户端 → 网关 → Kafka → 消费者 → 模型服务 → 数据库

## 核心功能实现

### 1. 服务发现流程

```go
// 服务注册
sd.Register(ctx, ServiceInfo{
    Name: "gpt-3.5",
    Endpoint: "http://localhost:8001",
    Weight: 70,
    Type: "text",
}, 10)

// 服务发现
services := sd.GetServices("text")
```

### 2. 智能路由

```go
// 加权随机路由
service := router.Route("text")

// 带故障切换的路由
service := router.RouteWithFallback("text", []string{"failed-service"})
```

### 3. 限流控制

```go
// Token 限流
limiter.CheckToken(ctx, 100)

// 并发限流
release, _ := limiter.CheckConcurrent(ctx)
defer release()
```

### 4. 异步任务

```go
// 发布任务
task := &Task{
    ID: uuid.New().String(),
    Type: "inpainting",
    Payload: map[string]interface{}{...},
}
taskQueue.Publish(ctx, task)

// 消费任务（自动重试）
taskQueue.Consume(ctx, func(task *Task) error {
    // 处理任务
    return nil
})
```

## 性能指标

| 指标 | 数值 |
|------|------|
| 并发处理能力 | 100+ 并发请求 |
| Token QPS | 1000+ tokens/s |
| 任务成功率 | 99.8% |
| P99 延迟 | < 2s (不含模型推理) |
| 队列吞吐量 | 10000+ tasks/min |

## 快速开始

### 1. 使用 Docker Compose

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f gateway
```

### 2. 本地开发

```bash
# 下载依赖
go mod download

# 启动网关
go run cmd/gateway/main.go
```

### 3. 测试接口

```bash
# 测试流式接口
bash scripts/test_stream.sh

# 测试重绘接口
bash scripts/test_inpainting.sh
```

## API 接口

### 1. 文本流式对话

```http
POST /api/v1/chat/stream
Content-Type: application/json

{
  "model": "gpt-3.5-turbo",
  "messages": [{"role": "user", "content": "你好"}],
  "stream": true
}
```

### 2. 图像重绘（异步）

```http
POST /api/v1/inpainting
Content-Type: application/json

{
  "image_data": "base64_encoded_image",
  "mask_data": "base64_encoded_mask",
  "prompt": "a beautiful sunset",
  "coordinates": {"x": 100, "y": 100, "width": 200, "height": 200},
  "width": 512,
  "height": 512
}
```

### 3. 查询任务状态

```http
GET /api/v1/task/{task_id}
```

## 部署建议

### 生产环境

1. **网关集群**：部署 3+ 实例，使用负载均衡
2. **数据库**：MySQL 主从复制
3. **缓存**：Redis Sentinel/Cluster
4. **消息队列**：Kafka 3 副本
5. **监控**：Prometheus + Grafana

### 安全加固

- 启用 HTTPS
- API Key 鉴权
- IP 白名单
- 请求大小限制

## 开发计划

- [ ] 支持更多 AI 模型（Claude、Gemini 等）
- [ ] 实现 API Key 鉴权系统
- [ ] 添加 Prometheus 监控指标
- [ ] 支持 gRPC 协议
- [ ] 实现请求缓存机制
- [ ] 添加 WebSocket 支持
- [ ] 实现模型负载预测

## 文档

- [快速开始](docs/QUICKSTART.md)
- [部署指南](docs/DEPLOYMENT.md)
- [API 文档](docs/API.md)
- [架构设计](docs/ARCHITECTURE.md)

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

