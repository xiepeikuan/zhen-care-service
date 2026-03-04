//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"zhcare-service/internal/application"
	"zhcare-service/internal/domain/event"
	"zhcare-service/internal/domain/service"
	"zhcare-service/internal/infrastructure/config"
	"zhcare-service/internal/infrastructure/database"
	"zhcare-service/internal/infrastructure/logger"
	"zhcare-service/internal/infrastructure/redis"
	"zhcare-service/internal/infrastructure/server"
)

// App 应用程序结构
type App struct {
	Server   *server.Server
	Database *database.Database
	Redis    *redis.Redis
	Logger   *logger.Logger
}

// wireApp 构建应用依赖
func wireApp() (*App, error) {
	wire.Build(
		// 配置
		config.Load,

		// 基础设施层
		database.NewDatabase,
		redis.NewRedis,
		logger.NewLogger,
		server.NewServer,

		// 事件发布器
		event.NewInMemoryEventPublisher,

		// 领域服务
		service.NewOrderDomainService,
		service.NewUserDomainService,
		service.NewAttendantDomainService,

		// 应用服务
		application.NewOrderService,

		// 事件注册器
		application.NewEventRegistry,

		// 应用程序
		wire.Struct(new(App), "*"),
	)
	return &App{}, nil
}

// 提供器函数
func provideApp() (*App, error) {
	return wireApp()
}