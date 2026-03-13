# AI 网关部署指南

## 环境要求

### 基础环境
- Go 1.21+
- Docker & Docker Compose (可选)
- Git

### 依赖服务
- MySQL 5.7+ / 8.0+
- Redis 6.0+
- etcd 3.5+
- Kafka 2.8+
- Stable Diffusion API (可选，用于图像重绘)

## 快速启动

### 方式一：Docker Compose（推荐）

1. 克隆项目
```bash
git clone <repository-url>
cd ai-gateway
```

2. 启动所有服务
```bash
docker-compose up -d
```

3. 查看日志
```bash
docker-compose logs -f gateway
```

4. 访问网关
```
http://localhost:8080
```

### 方式二：本地开发

1. 安装依赖
```bash
go mod download
```

2. 启动依赖服务（MySQL、Redis、etcd、Kafka）
```bash
# 使用 Docker 启动依赖服务
docker-compose up -d mysql redis etcd zookeeper kafka
```

3. 初始化数据库
```bash
mysql -u root -p < scripts/init.sql
```

4. 修改配置文件
编辑 `config/config.yaml`，配置数据库连接等信息

5. 启动网关
```bash
go run cmd/gateway/main.go
# 或使用 Makefile
make run
```

## 配置说明

### 核心配置项

```yaml
server:
  port: 8080              # 服务端口
  read_timeout: 60s       # 读超时
  write_timeout: 60s      # 写超时

etcd:
  endpoints:
    - localhost:2379      # etcd 地址

redis:
  addr: localhost:6379    # Redis 地址
  password: ""            # Redis 密码
  db: 0                   # 数据库编号

mysql:
  host: localhost
  port: 3306
  user: root
  password: ""            # 数据库密码
  database: ai_gateway

kafka:
  brokers:
    - localhost:9092      # Kafka 地址
  topic: ai-tasks         # 任务队列主题

sentinel:
  token_qps_limit: 1000   # Token QPS 限制
  concurrent_limit: 100   # 并发限制

inpainting:
  sd_endpoint: http://localhost:7860  # SD API 地址
  max_retry: 3                        # 最大重试次数
```

## 服务注册

后端服务需要注册到 etcd，网关才能发现并路由请求。

### 注册示例（Go）

```go
import (
    "context"
    "encoding/json"
    clientv3 "go.etcd.io/etcd/client/v3"
)

func registerService() {
    client, _ := clientv3.New(clientv3.Config{
        Endpoints: []string{"localhost:2379"},
    })
    
    service := map[string]interface{}{
        "name":     "gpt-3.5",
        "endpoint": "http://localhost:8001",
        "weight":   70,
        "type":     "text",
    }
    
    data, _ := json.Marshal(service)
    lease, _ := client.Grant(context.Background(), 10)
    
    client.Put(
        context.Background(),
        "/ai-gateway/services/text/gpt-3.5",
        string(data),
        clientv3.WithLease(lease.ID),
    )
    
    client.KeepAlive(context.Background(), lease.ID)
}
```

## 测试接口

### 1. 测试文本流式接口

```bash
bash scripts/test_stream.sh
```

或手动测试：
```bash
curl -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "你好"}],
    "stream": true
  }'
```

### 2. 测试图像重绘接口

```bash
bash scripts/test_inpainting.sh
```

## 生产部署建议

### 1. 高可用部署

- 网关集群：部署多个网关实例，使用 Nginx/HAProxy 负载均衡
- 数据库：MySQL 主从复制或集群
- Redis：Redis Sentinel 或 Cluster
- Kafka：多副本配置

### 2. 监控告警

- 接入 Prometheus + Grafana 监控
- 配置关键指标告警：
  - 请求成功率
  - 响应时间 P99
  - Token 消耗速率
  - 任务队列积压

### 3. 安全加固

- 启用 HTTPS
- 添加 API Key 鉴权
- 配置 IP 白名单
- 限制请求大小

### 4. 性能优化

- 调整 Go 运行时参数：`GOMAXPROCS`
- 优化数据库连接池
- 启用 Redis 缓存
- 配置合理的限流阈值

## 常见问题

### Q1: 服务启动失败
检查依赖服务是否正常运行：
```bash
docker-compose ps
```

### Q2: 无法连接数据库
确认数据库配置正确，并且数据库已创建：
```bash
mysql -u root -p -e "CREATE DATABASE ai_gateway;"
```

### Q3: Kafka 消费者无法启动
检查 Kafka 主题是否存在：
```bash
docker exec -it ai-gateway-kafka kafka-topics --list --bootstrap-server localhost:9092
```

### Q4: 服务发现失败
确认 etcd 正常运行，并且服务已注册：
```bash
docker exec -it ai-gateway-etcd etcdctl get --prefix /ai-gateway/services/
```

## 维护命令

```bash
# 查看服务状态
docker-compose ps

# 重启网关
docker-compose restart gateway

# 查看日志
docker-compose logs -f gateway

# 停止所有服务
docker-compose down

# 清理数据（谨慎使用）
docker-compose down -v
```

## 扩展开发

### 添加新的路由规则

编辑 `internal/router/router.go`，实现自定义路由策略。

### 添加新的限流规则

编辑 `internal/limiter/limiter.go`，配置 Sentinel 规则。

### 添加新的任务类型

1. 在 `internal/queue/task_queue.go` 添加任务处理逻辑
2. 在 `cmd/gateway/main.go` 的 `processTask` 函数中添加分支处理

## 技术支持

如有问题，请提交 Issue 或联系开发团队。

