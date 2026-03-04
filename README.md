# 陪诊服务平台后端

基于领域驱动设计（DDD）原则构建的陪诊服务平台后端系统。

## 项目概述

本项目为陪诊服务平台提供后端API服务，支持用户端、陪诊师端和管理后台三个小程序的业务需求。

### 核心功能

- 🔐 微信小程序登录认证
- 👥 用户管理（患者、陪诊师、管理员）
- 📋 订单管理（创建、确认、执行、完成）
- 💰 支付集成（微信支付）
- 📱 消息推送（模板消息）
- 📞 虚拟号码（隐私保护）
- 📊 数据统计和监控

## 技术架构

### DDD分层架构

```
zhcare-service/
├── cmd/api/                    # 应用入口
├── internal/
│   ├── application/            # 应用层：用例编排
│   ├── domain/                 # 领域层：核心业务逻辑
│   │   ├── model/              # 聚合根、实体、值对象
│   │   ├── service/            # 领域服务
│   │   ├── repository/         # 仓储接口
│   │   └── event/              # 领域事件
│   └── infrastructure/         # 基础设施层
│       ├── persistence/        # 数据持久化
│       ├── wechat/             # 微信服务
│       ├── voip/               # 虚拟号码
│       └── mq/                 # 消息队列
├── pkg/                        # 公共工具包
├── configs/                    # 配置文件
└── scripts/                    # 部署脚本
```

### 技术栈

- **语言**: Go 1.21+
- **框架**: Gin (HTTP), GORM (ORM)
- **数据库**: PostgreSQL
- **缓存**: Redis
- **消息队列**: RabbitMQ/Machinery
- **依赖注入**: Google Wire
- **容器化**: Docker & Docker Compose

## 快速开始

### 环境要求

- Go 1.21+
- Docker & Docker Compose
- Make (可选)

### 1. 克隆项目

```bash
git clone <repository-url>
cd zhcare-service
```

### 2. 配置环境

复制配置文件并修改：

```bash
cp configs/config.yaml.example configs/config.yaml
```

### 3. 启动开发环境

使用Docker Compose一键启动：

```bash
make dev
# 或者
docker-compose up -d
```

### 4. 访问服务

- API服务: http://localhost:8080
- 健康检查: http://localhost:8080/healthz
- 数据库: localhost:5432
- Redis: localhost:6379
- RabbitMQ管理界面: http://localhost:15672

## 开发指南

### 项目结构说明

#### 领域层 (Domain Layer)

**聚合根**:
- `User`: 用户聚合根，管理用户基本信息和状态
- `Attendant`: 陪诊师聚合根，管理陪诊师认证和服务信息
- `Order`: 订单聚合根，管理订单生命周期和状态变更

**领域服务**:
- `PricingService`: 价格计算服务，处理复杂的定价逻辑

**仓储接口**:
- 定义数据访问的抽象接口，不依赖具体实现

#### 应用层 (Application Layer)

- `OrderService`: 订单应用服务，编排订单相关用例
- `EventHandlers`: 领域事件处理器
- `EventRegistry`: 事件注册和发布管理

#### 基础设施层 (Infrastructure Layer)

- 实现仓储接口
- 集成外部服务（微信、支付、短信等）
- 消息队列和缓存

### 开发命令

```bash
# 编译项目
make build

# 运行项目
make run

# 运行测试
make test

# 代码检查
make lint

# 格式化代码
make fmt

# 生成依赖注入代码
make wire

# 查看所有命令
make help
```

### 领域事件

系统使用领域事件实现业务解耦：

```go
// 订单确认事件
type OrderConfirmedEvent struct {
    OrderID     string
    PatientID   string
    AttendantID string
    ServiceDate time.Time
}

// 事件处理器
func (h *OrderConfirmedEventHandler) Handle(event event.DomainEvent) error {
    // 发送通知、生成虚拟号码等
}
```

### API设计

遵循RESTful设计原则：

```
POST   /api/v1/orders              # 创建订单
GET    /api/v1/orders/:id          # 获取订单详情
PUT    /api/v1/orders/:id/confirm  # 确认订单
PUT    /api/v1/orders/:id/complete # 完成订单
```

## 部署指南

### Docker部署

```bash
# 构建镜像
make docker-build

# 启动服务
make docker-run
```

### 生产环境

1. 修改配置文件中的生产环境配置
2. 设置环境变量
3. 使用Docker Compose或Kubernetes部署

### 环境变量

```bash
ZHCARE_DATABASE_HOST=localhost
ZHCARE_DATABASE_USER=zhcare
ZHCARE_DATABASE_PASSWORD=your_password
ZHCARE_REDIS_HOST=localhost
ZHCARE_WECHAT_APP_ID=your_app_id
ZHCARE_WECHAT_APP_SECRET=your_app_secret
```

## 监控和日志

### 健康检查

```bash
curl http://localhost:8080/healthz
```

### 日志查看

```bash
# 查看应用日志
make logs

# 查看特定服务日志
docker-compose logs -f app
```

### 监控指标

- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin123)

## 测试

### 单元测试

```bash
make test
```

### 集成测试

```bash
go test -tags=integration ./...
```

### API测试

使用Postman或curl测试API接口。

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交代码
4. 创建Pull Request

### 代码规范

- 遵循Go官方代码规范
- 使用golangci-lint进行代码检查
- 添加必要的单元测试
- 更新相关文档

## 许可证

MIT License

## 联系方式

- 作者: xiepk
- 邮箱: your-email@example.com

---

## 更新日志

### v1.0.0 (2024-01-01)
- 初始版本发布
- 实现DDD架构
- 完成核心业务功能