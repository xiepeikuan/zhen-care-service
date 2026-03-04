package model

import "zhcare-service/internal/domain/event"

// AttendantAppliedEvent 陪诊师申请事件
// @author xiepk
type AttendantAppliedEvent struct {
	event.BaseDomainEvent
	AttendantID string `json:"attendant_id"`
	UserID      string `json:"user_id"`
	RealName    string `json:"real_name"`
}

// AttendantApprovedEvent 陪诊师审核通过事件
type AttendantApprovedEvent struct {
	event.BaseDomainEvent
	AttendantID string `json:"attendant_id"`
	UserID      string `json:"user_id"`
	ApprovedBy  string `json:"approved_by"`
}

// AttendantRejectedEvent 陪诊师审核拒绝事件
type AttendantRejectedEvent struct {
	event.BaseDomainEvent
	AttendantID string `json:"attendant_id"`
	UserID      string `json:"user_id"`
	Reason      string `json:"reason"`
	RejectedBy  string `json:"rejected_by"`
}

// AttendantSuspendedEvent 陪诊师暂停服务事件
type AttendantSuspendedEvent struct {
	event.BaseDomainEvent
	AttendantID string `json:"attendant_id"`
	UserID      string `json:"user_id"`
	Reason      string `json:"reason"`
}