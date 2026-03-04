package model

import "zhcare-service/internal/domain/event"

// OrderCreatedEvent 订单创建事件
// @author xiepk
type OrderCreatedEvent struct {
	event.BaseDomainEvent
	OrderID     string `json:"order_id"`
	OrderNo     string `json:"order_no"`
	PatientID   string `json:"patient_id"`
	ServiceType string `json:"service_type"`
	TotalPrice  int    `json:"total_price"`
}

// OrderConfirmedEvent 订单确认事件
type OrderConfirmedEvent struct {
	event.BaseDomainEvent
	OrderID     string `json:"order_id"`
	OrderNo     string `json:"order_no"`
	PatientID   string `json:"patient_id"`
	AttendantID string `json:"attendant_id"`
}

// OrderStartedEvent 服务开始事件
type OrderStartedEvent struct {
	event.BaseDomainEvent
	OrderID     string `json:"order_id"`
	OrderNo     string `json:"order_no"`
	AttendantID string `json:"attendant_id"`
}

// OrderCompletedEvent 订单完成事件
type OrderCompletedEvent struct {
	event.BaseDomainEvent
	OrderID     string `json:"order_id"`
	OrderNo     string `json:"order_no"`
	PatientID   string `json:"patient_id"`
	AttendantID string `json:"attendant_id"`
	TotalPrice  int    `json:"total_price"`
}

// OrderCancelledEvent 订单取消事件
type OrderCancelledEvent struct {
	event.BaseDomainEvent
	OrderID     string  `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	PatientID   string  `json:"patient_id"`
	AttendantID *string `json:"attendant_id"`
	Reason      string  `json:"reason"`
	CancelledBy string  `json:"cancelled_by"`
}

// PaymentSucceededEvent 支付成功事件
type PaymentSucceededEvent struct {
	event.BaseDomainEvent
	OrderID   string `json:"order_id"`
	OrderNo   string `json:"order_no"`
	PatientID string `json:"patient_id"`
	Amount    int    `json:"amount"`
	PaymentID string `json:"payment_id"`
}

// OrderReviewedEvent 订单评价事件
type OrderReviewedEvent struct {
	event.BaseDomainEvent
	OrderID     string  `json:"order_id"`
	AttendantID string  `json:"attendant_id"`
	Rating      float64 `json:"rating"`
	Review      string  `json:"review"`
}