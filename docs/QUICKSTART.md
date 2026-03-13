# 快速开始指南

## 5 分钟快速体验

### 步骤 1：启动服务

使用 Docker Compose 一键启动所有依赖服务：

```bash
docker-compose up -d
```

等待所有服务启动完成（约 30 秒）。

### 步骤 2：初始化数据库

```bash
# Windows PowerShell
Get-Content scripts\init.sql | docker exec -i ai-gateway-mysql mysql -uroot -proot123

# Linux/Mac
docker exec -i ai-gateway-mysql mysql -uroot -proot123 < scripts/init.sql
```

### 步骤 3：启动网关

```bash
go run cmd/gateway/main.go
```

看到以下输出表示启动成功：
```
AI网关启动成功，监听地址: 0.0.0.0:8080
```

### 步骤 4：测试接口

#### 测试文本流式接口

```bash
curl -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"gpt-3.5-turbo\",\"messages\":[{\"role\":\"user\",\"content\":\"你好\"}],\"stream\":true}"
```

#### 测试图像重绘接口

```bash
curl -X POST http://localhost:8080/api/v1/inpainting \
  -H "Content-Type: application/json" \
  -d "{\"image_data\":\"base64_image\",\"mask_data\":\"base64_mask\",\"prompt\":\"a sunset\",\"coordinates\":{\"x\":100,\"y\":100,\"width\":200,\"height\":200},\"width\":512,\"height\":512}"
```

返回任务 ID：
```json
{
  "task_id": "uuid",
  "trace_id": "uuid",
  "status": "pending"
}
```

#### 查询任务状态

```bash
curl http://localhost:8080/api/v1/task/{task_id}
```

## 项目结构说明

```
ai-gateway/
├── cmd/gateway/          # 主程序入口
├── internal/             # 内部包
│   ├── config/          # 配置管理
│   ├── discovery/       # 服务发现（etcd）
│   ├── router/          # 智能路由
│   ├── limiter/         # 限流熔断（Sentinel）
│   ├── sse/             # SSE 流式处理
│   ├── queue/           # Kafka 任务队列
│   ├── inpainting/      # 图像重绘服务
│   ├── handler/         # HTTP 处理器
│   ├── model/           # 数据模型
│   └── repository/      # 数据访问层
├── config/              # 配置文件
├── scripts/             # 脚本工具
└── docs/                # 文档
```

## 核心功能说明

### 1. 服务发现与注册

网关通过 etcd 实现服务的自动发现：
- 后端服务启动时注册到 etcd
- 网关监听 etcd 变化，动态更新服务列表
- 支持服务健康检查和自动剔除

### 2. 智能路由

根据任务类型自动路由到对应服务：
- `text` → 文本模型服务
- `image` → 图像模型服务
- `inpainting` → SD 重绘服务
- `agent` → Agent 服务

支持加权路由和故障切换。

### 3. SSE 流式响应

实现大模型流式响应的实时转发：
- 保持长连接
- 逐块转发数据
- 支持事件流格式

### 4. 限流熔断

基于 Sentinel-Go 实现多维度限流：
- Token QPS 限流
- 并发数限流
- 队列排队机制

### 5. 异步任务队列

通过 Kafka 实现异步任务处理：
- 削峰填谷
- 指数退避重试
- 死信队列容灾

### 6. 全链路追踪

每个请求分配唯一 TraceID：
- 贯穿整个调用链路
- 记录到数据库
- 便于问题排查

## 开发调试

### 使用 Makefile

```bash
# 编译项目
make build

# 运行项目
make run

# 运行测试
make test

# 代码格式化
make fmt

# 清理编译文件
make clean
```

### 查看日志

```bash
# 网关日志
docker-compose logs -f gateway

# Kafka 日志
docker-compose logs -f kafka

# MySQL 日志
docker-compose logs -f mysql
```

### 调试技巧

1. 使用 TraceID 追踪请求
2. 查看数据库中的请求日志表
3. 监控 Kafka 消息队列
4. 检查 etcd 中的服务注册信息

## 下一步

- 阅读 [部署指南](docs/DEPLOYMENT.md) 了解生产部署
- 查看 [API 文档](docs/API.md) 了解接口详情
- 参考 [架构设计](docs/ARCHITECTURE.md) 了解系统设计

## 常见问题

**Q: 如何添加新的模型服务？**

A: 将服务注册到 etcd，网关会自动发现并路由。

**Q: 如何调整限流参数？**

A: 修改 `config/config.yaml` 中的 `sentinel` 配置。

**Q: 如何查看任务执行情况？**

A: 查询数据库中的 `task_records` 表。

**Q: 支持哪些图像格式？**

A: 支持 PNG、JPG、JPEG、WebP 格式。

