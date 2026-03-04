package application

import (
	"context"
	"zhcare-service/internal/domain/event"
	"zhcare-service/internal/domain/model"
)

// EventRegistry 事件注册器
// @author xiepk
type EventRegistry struct {
	publisher event.EventPublisher
}

// NewEventRegistry 创建事件注册器
func NewEventRegistry(publisher event.EventPublisher) *EventRegistry {
	return &EventRegistry{
		publisher: publisher,
	}
}

// RegisterAllHandlers 注册所有事件处理器
func (r *EventRegistry) RegisterAllHandlers() {
	// 注册订单相关事件处理器
	r.publisher.Subscribe("OrderCreatedEvent", &OrderCreatedEventHandler{})
	r.publisher.Subscribe("OrderConfirmedEvent", &OrderConfirmedEventHandler{})
	r.publisher.Subscribe("OrderCompletedEvent", &OrderCompletedEventHandler{})
	r.publisher.Subscribe("PaymentSucceededEvent", &PaymentSucceededEventHandler{})
	
	// 注册用户相关事件处理器
	r.publisher.Subscribe("UserLoggedInEvent", &UserLoggedInEventHandler{})
	
	// 注册陪诊师相关事件处理器
	r.publisher.Subscribe("AttendantApprovedEvent", &AttendantApprovedEventHandler{})
}

// PublishDomainEvents 发布聚合根中的领域事件
func (r *EventRegistry) PublishDomainEvents(ctx context.Context, aggregateRoot interface{}) error {
	switch ar := aggregateRoot.(type) {
	case *model.Order:
		events := ar.GetDomainEvents()
		for _, event := range events {
			if err := r.publisher.Publish(ctx, event); err != nil {
				return err
			}
		}
		ar.ClearDomainEvents()
	case *model.User:
		events := ar.GetDomainEvents()
		for _, event := range events {
			if err := r.publisher.Publish(ctx, event); err != nil {
				return err
			}
		}
		ar.ClearDomainEvents()
	case *model.Attendant:
		events := ar.GetDomainEvents()
		for _, event := range events {
			if err := r.publisher.Publish(ctx, event); err != nil {
				return err
			}
		}
		ar.ClearDomainEvents()
	}
	return nil
}

// PublishBatchDomainEvents 批量发布领域事件
func (r *EventRegistry) PublishBatchDomainEvents(ctx context.Context, aggregateRoots ...interface{}) error {
	var allEvents []event.DomainEvent
	
	// 收集所有事件
	for _, ar := range aggregateRoots {
		switch aggregateRoot := ar.(type) {
		case *model.Order:
			events := aggregateRoot.GetDomainEvents()
			allEvents = append(allEvents, events...)
			aggregateRoot.ClearDomainEvents()
		case *model.User:
			events := aggregateRoot.GetDomainEvents()
			allEvents = append(allEvents, events...)
			aggregateRoot.ClearDomainEvents()
		case *model.Attendant:
			events := aggregateRoot.GetDomainEvents()
			allEvents = append(allEvents, events...)
			aggregateRoot.ClearDomainEvents()
		}
	}
	
	// 批量发布事件
	return r.publisher.PublishBatch(ctx, allEvents)
}