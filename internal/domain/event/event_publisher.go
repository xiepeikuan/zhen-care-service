package event

import (
	"context"
	"sync"
)

// EventHandler 事件处理器接口
// @author xiepk
type EventHandler interface {
	Handle(ctx context.Context, event DomainEvent) error
}

// EventPublisher 事件发布器接口
// @author xiepk
type EventPublisher interface {
	Publish(ctx context.Context, event DomainEvent) error
	PublishBatch(ctx context.Context, events []DomainEvent) error
	Subscribe(eventType string, handler EventHandler)
	Unsubscribe(eventType string, handler EventHandler)
}

// InMemoryEventPublisher 内存事件发布器实现
// @author xiepk
type InMemoryEventPublisher struct {
	handlers map[string][]EventHandler
	mutex    sync.RWMutex
}

// NewInMemoryEventPublisher 创建内存事件发布器
func NewInMemoryEventPublisher() EventPublisher {
	return &InMemoryEventPublisher{
		handlers: make(map[string][]EventHandler),
	}
}

// Publish 发布单个事件
func (p *InMemoryEventPublisher) Publish(ctx context.Context, event DomainEvent) error {
	p.mutex.RLock()
	handlers, exists := p.handlers[event.EventType()]
	p.mutex.RUnlock()
	
	if !exists {
		return nil
	}
	
	for _, handler := range handlers {
		if err := handler.Handle(ctx, event); err != nil {
			// 记录错误但继续处理其他处理器
			// TODO: 添加日志记录
			continue
		}
	}
	
	return nil
}

// PublishBatch 批量发布事件
func (p *InMemoryEventPublisher) PublishBatch(ctx context.Context, events []DomainEvent) error {
	for _, event := range events {
		if err := p.Publish(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe 订阅事件
func (p *InMemoryEventPublisher) Subscribe(eventType string, handler EventHandler) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	
	p.handlers[eventType] = append(p.handlers[eventType], handler)
}

// Unsubscribe 取消订阅事件
func (p *InMemoryEventPublisher) Unsubscribe(eventType string, handler EventHandler) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	
	handlers, exists := p.handlers[eventType]
	if !exists {
		return
	}
	
	// 移除指定的处理器
	for i, h := range handlers {
		if h == handler {
			p.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}
}