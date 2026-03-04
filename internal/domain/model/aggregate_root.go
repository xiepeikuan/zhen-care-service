package model

import (
	"time"
	"zhcare-service/internal/domain/event"
)

// AggregateRoot 聚合根基类
// @author xiepk
type AggregateRoot struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	Version   int       `json:"version" gorm:"default:1"` // 乐观锁版本号
	
	// 领域事件集合（不持久化）
	domainEvents []event.DomainEvent `gorm:"-"`
}

// AddDomainEvent 添加领域事件
func (ar *AggregateRoot) AddDomainEvent(event event.DomainEvent) {
	ar.domainEvents = append(ar.domainEvents, event)
}

// GetDomainEvents 获取所有领域事件
func (ar *AggregateRoot) GetDomainEvents() []event.DomainEvent {
	return ar.domainEvents
}

// ClearDomainEvents 清空领域事件（通常在事件发布后调用）
func (ar *AggregateRoot) ClearDomainEvents() {
	ar.domainEvents = nil
}

// IncrementVersion 增加版本号（乐观锁）
func (ar *AggregateRoot) IncrementVersion() {
	ar.Version++
}