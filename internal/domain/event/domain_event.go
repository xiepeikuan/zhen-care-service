package event

import "time"

// DomainEvent 领域事件接口
// @author xiepk
type DomainEvent interface {
	// EventID 事件唯一标识
	EventID() string
	// EventType 事件类型
	EventType() string
	// OccurredOn 事件发生时间
	OccurredOn() time.Time
	// AggregateID 聚合根ID
	AggregateID() string
}

// BaseDomainEvent 领域事件基础实现
type BaseDomainEvent struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	OccurredAt  time.Time `json:"occurred_at"`
	AggregateId string    `json:"aggregate_id"`
}

func (e BaseDomainEvent) EventID() string {
	return e.ID
}

func (e BaseDomainEvent) EventType() string {
	return e.Type
}

func (e BaseDomainEvent) OccurredOn() time.Time {
	return e.OccurredAt
}

func (e BaseDomainEvent) AggregateID() string {
	return e.AggregateId
}