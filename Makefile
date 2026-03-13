.PHONY: all build run test clean docker-build docker-up docker-down

# 变量定义
BINARY_NAME=gateway
MAIN_PATH=cmd/gateway/main.go
CONFIG_PATH=config/config.yaml

# 默认目标
all: build

# 编译项目
build:
	@echo "正在编译..."
	go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "编译完成: $(BINARY_NAME)"

# 运行项目
run:
	@echo "启动 AI 网关..."
	go run $(MAIN_PATH)

# 运行测试
test:
	@echo "运行测试..."
	go test -v ./...

# 清理编译文件
clean:
	@echo "清理编译文件..."
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe

# 下载依赖
deps:
	@echo "下载依赖..."
	go mod download
	go mod tidy

# 构建 Docker 镜像
docker-build:
	@echo "构建 Docker 镜像..."
	docker build -t ai-gateway:latest .

# 启动 Docker Compose
docker-up:
	@echo "启动服务..."
	docker-compose up -d

# 停止 Docker Compose
docker-down:
	@echo "停止服务..."
	docker-compose down

# 查看日志
logs:
	docker-compose logs -f gateway

# 代码格式化
fmt:
	@echo "格式化代码..."
	go fmt ./...

# 代码检查
lint:
	@echo "代码检查..."
	golangci-lint run

# 初始化数据库
init-db:
	@echo "初始化数据库..."
	mysql -u root -p < scripts/init.sql

# 帮助信息
help:
	@echo "可用命令:"
	@echo "  make build       - 编译项目"
	@echo "  make run         - 运行项目"
	@echo "  make test        - 运行测试"
	@echo "  make clean       - 清理编译文件"
	@echo "  make deps        - 下载依赖"
	@echo "  make docker-build - 构建 Docker 镜像"
	@echo "  make docker-up   - 启动 Docker Compose"
	@echo "  make docker-down - 停止 Docker Compose"
	@echo "  make logs        - 查看日志"
	@echo "  make fmt         - 格式化代码"
	@echo "  make lint        - 代码检查"

