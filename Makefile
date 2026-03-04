# 陪诊服务项目 Makefile
# @author xiepk

.PHONY: help build run test clean docker-build docker-run docker-stop wire deps lint fmt vet

# 默认目标
help:
	@echo "陪诊服务项目管理命令："
	@echo "  build        - 编译项目"
	@echo "  run          - 运行项目"
	@echo "  test         - 运行测试"
	@echo "  clean        - 清理构建文件"
	@echo "  docker-build - 构建Docker镜像"
	@echo "  docker-run   - 运行Docker容器"
	@echo "  docker-stop  - 停止Docker容器"
	@echo "  wire         - 生成依赖注入代码"
	@echo "  deps         - 下载依赖"
	@echo "  lint         - 代码检查"
	@echo "  fmt          - 格式化代码"
	@echo "  vet          - 静态分析"

# 项目变量
APP_NAME=zhcare-service
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date +%Y-%m-%d_%H:%M:%S)
GO_VERSION=$(shell go version | awk '{print $$3}')

# 构建标志
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GoVersion=${GO_VERSION}"

# 编译项目
build:
	@echo "编译项目..."
	@go build ${LDFLAGS} -o bin/${APP_NAME} ./cmd/api
	@echo "编译完成: bin/${APP_NAME}"

# 运行项目
run:
	@echo "运行项目..."
	@go run ./cmd/api

# 运行测试
test:
	@echo "运行测试..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "测试完成，覆盖率报告: coverage.html"

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@rm -f wire_gen.go
	@echo "清理完成"

# 构建Docker镜像
docker-build:
	@echo "构建Docker镜像..."
	@docker build -t ${APP_NAME}:${VERSION} .
	@docker tag ${APP_NAME}:${VERSION} ${APP_NAME}:latest
	@echo "Docker镜像构建完成"

# 运行Docker容器
docker-run:
	@echo "启动Docker容器..."
	@docker-compose up -d
	@echo "Docker容器启动完成"

# 停止Docker容器
docker-stop:
	@echo "停止Docker容器..."
	@docker-compose down
	@echo "Docker容器已停止"

# 生成依赖注入代码
wire:
	@echo "生成依赖注入代码..."
	@wire ./...
	@echo "依赖注入代码生成完成"

# 下载依赖
deps:
	@echo "下载依赖..."
	@go mod download
	@go mod tidy
	@echo "依赖下载完成"

# 代码检查
lint:
	@echo "代码检查..."
	@golangci-lint run
	@echo "代码检查完成"

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "代码格式化完成"

# 静态分析
vet:
	@echo "静态分析..."
	@go vet ./...
	@echo "静态分析完成"

# 安装开发工具
install-tools:
	@echo "安装开发工具..."
	@go install github.com/google/wire/cmd/wire@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "开发工具安装完成"

# 数据库迁移
migrate-up:
	@echo "执行数据库迁移..."
	@docker-compose exec postgres psql -U zhcare -d zhcare_db -f /docker-entrypoint-initdb.d/init.sql
	@echo "数据库迁移完成"

# 查看日志
logs:
	@docker-compose logs -f app

# 进入容器
shell:
	@docker-compose exec app sh

# 重启服务
restart:
	@docker-compose restart app

# 完整构建流程
all: clean deps wire fmt vet test build
	@echo "完整构建流程完成"

# 开发环境启动
dev: docker-run
	@echo "开发环境启动完成"
	@echo "应用地址: http://localhost:8080"
	@echo "数据库地址: localhost:5432"
	@echo "Redis地址: localhost:6379"
	@echo "RabbitMQ管理界面: http://localhost:15672"