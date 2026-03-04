package model

import "zhcare-service/internal/domain/event"

// UserRegisteredEvent 用户注册事件
// @author xiepk
type UserRegisteredEvent struct {
	event.BaseDomainEvent
	UserID   string `json:"user_id"`
	OpenID   string `json:"open_id"`
	UserType string `json:"user_type"`
}

// UserActivatedEvent 用户激活事件
type UserActivatedEvent struct {
	event.BaseDomainEvent
	UserID string `json:"user_id"`
}

// UserBlockedEvent 用户封禁事件
type UserBlockedEvent struct {
	event.BaseDomainEvent
	UserID string `json:"user_id"`
	Reason string `json:"reason"`
}

// UserLoggedInEvent 用户登录事件
type UserLoggedInEvent struct {
	event.BaseDomainEvent
	UserID string `json:"user_id"`
}