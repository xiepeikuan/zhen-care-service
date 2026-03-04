package model

import (
	"errors"
	"time"
	"zhcare-service/internal/domain/event"
	"github.com/google/uuid"
)

// OrderStatus 订单状态
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"    // 待接单
	OrderStatusConfirmed  OrderStatus = "confirmed"  // 已接单
	OrderStatusInProgress OrderStatus = "in_progress" // 服务中
	OrderStatusCompleted  OrderStatus = "completed"  // 已完成
	OrderStatusCancelled  OrderStatus = "cancelled"  // 已取消
	OrderStatusRefunded   OrderStatus = "refunded"   // 已退款
)

// PaymentStatus 支付状态
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"   // 待支付
	PaymentStatusPaid      PaymentStatus = "paid"      // 已支付
	PaymentStatusRefunding PaymentStatus = "refunding" // 退款中
	PaymentStatusRefunded  PaymentStatus = "refunded"  // 已退款
)

// ServiceType 服务类型
type ServiceType string

const (
	ServiceTypeAccompany ServiceType = "accompany" // 陪诊
	ServiceTypeQueue     ServiceType = "queue"     // 排队
	ServiceTypePickup    ServiceType = "pickup"    // 取药
)

// Order 订单聚合根
// @author xiepk
type Order struct {
	AggregateRoot
	
	// 订单基本信息
	OrderNo     string      `json:"order_no" gorm:"uniqueIndex;size:32;not null"` // 订单号
	PatientID   string      `json:"patient_id" gorm:"index;not null"`             // 患者ID
	AttendantID *string     `json:"attendant_id" gorm:"index"`                    // 陪诊师ID（可为空）
	
	// 服务信息
	ServiceType   ServiceType `json:"service_type" gorm:"type:varchar(20);not null"` // 服务类型
	Hospital      string      `json:"hospital" gorm:"size:200;not null"`             // 医院名称
	Department    string      `json:"department" gorm:"size:100"`                    // 科室
	ServiceDate   time.Time   `json:"service_date" gorm:"not null"`                  // 服务日期
	ServiceTime   string      `json:"service_time" gorm:"size:20;not null"`          // 服务时间段
	Duration      int         `json:"duration" gorm:"default:2"`                     // 服务时长（小时）
	
	// 患者信息
	PatientName   string `json:"patient_name" gorm:"size:50;not null"`   // 患者姓名
	PatientPhone  string `json:"patient_phone" gorm:"size:20;not null"`  // 患者手机
	PatientGender int    `json:"patient_gender" gorm:"default:0"`        // 患者性别
	PatientAge    int    `json:"patient_age" gorm:"default:0"`           // 患者年龄
	
	// 地址信息
	HospitalAddress string  `json:"hospital_address" gorm:"size:500"`     // 医院地址
	Latitude        float64 `json:"latitude"`                             // 纬度
	Longitude       float64 `json:"longitude"`                            // 经度
	
	// 费用信息
	BasePrice    int `json:"base_price" gorm:"not null"`    // 基础价格（分）
	ExtraPrice   int `json:"extra_price" gorm:"default:0"`  // 额外费用（分）
	TotalPrice   int `json:"total_price" gorm:"not null"`   // 总价格（分）
	ActualPrice  int `json:"actual_price" gorm:"default:0"` // 实际支付金额（分）
	
	// 状态信息
	Status        OrderStatus   `json:"status" gorm:"type:varchar(20);default:'pending'"` // 订单状态
	PaymentStatus PaymentStatus `json:"payment_status" gorm:"type:varchar(20);default:'pending'"` // 支付状态
	
	// 时间信息
	ConfirmedAt *time.Time `json:"confirmed_at"` // 接单时间
	StartedAt   *time.Time `json:"started_at"`   // 开始服务时间
	CompletedAt *time.Time `json:"completed_at"` // 完成时间
	CancelledAt *time.Time `json:"cancelled_at"` // 取消时间
	
	// 备注信息
	Remark       string `json:"remark" gorm:"size:1000"`        // 订单备注
	CancelReason string `json:"cancel_reason" gorm:"size:500"`  // 取消原因
	
	// 评价信息
	Rating      float64 `json:"rating" gorm:"default:0"`        // 评分
	Review      string  `json:"review" gorm:"size:1000"`        // 评价内容
	ReviewedAt  *time.Time `json:"reviewed_at"`                 // 评价时间
	
	// 联系信息（虚拟号码）
	VirtualPhone string `json:"virtual_phone" gorm:"size:20"` // 虚拟号码
}

// NewOrder 创建新订单
func NewOrder(patientID, hospital, department, patientName, patientPhone string, 
	serviceType ServiceType, serviceDate time.Time, serviceTime string, 
	duration int, basePrice int) (*Order, error) {
	
	if patientID == "" {
		return nil, errors.New("患者ID不能为空")
	}
	if hospital == "" {
		return nil, errors.New("医院不能为空")
	}
	if patientName == "" {
		return nil, errors.New("患者姓名不能为空")
	}
	if patientPhone == "" {
		return nil, errors.New("患者手机号不能为空")
	}
	if basePrice <= 0 {
		return nil, errors.New("基础价格必须大于0")
	}
	if duration <= 0 {
		return nil, errors.New("服务时长必须大于0")
	}
	
	orderNo := generateOrderNo()
	
	order := &Order{
		AggregateRoot: AggregateRoot{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Version:   1,
		},
		OrderNo:       orderNo,
		PatientID:     patientID,
		ServiceType:   serviceType,
		Hospital:      hospital,
		Department:    department,
		ServiceDate:   serviceDate,
		ServiceTime:   serviceTime,
		Duration:      duration,
		PatientName:   patientName,
		PatientPhone:  patientPhone,
		BasePrice:     basePrice,
		TotalPrice:    basePrice,
		Status:        OrderStatusPending,
		PaymentStatus: PaymentStatusPending,
	}
	
	// 发布订单创建事件
	order.AddDomainEvent(&OrderCreatedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderCreated",
			OccurredAt:  time.Now(),
			AggregateId: order.ID,
		},
		OrderID:     order.ID,
		OrderNo:     orderNo,
		PatientID:   patientID,
		ServiceType: string(serviceType),
		TotalPrice:  basePrice,
	})
	
	return order, nil
}

// Confirm 陪诊师接单
func (o *Order) Confirm(attendantID string) error {
	if o.Status != OrderStatusPending {
		return errors.New("订单不可接单")
	}
	if o.PaymentStatus != PaymentStatusPaid {
		return errors.New("订单未支付，不能接单")
	}
	if attendantID == "" {
		return errors.New("陪诊师ID不能为空")
	}
	
	now := time.Now()
	o.Status = OrderStatusConfirmed
	o.AttendantID = &attendantID
	o.ConfirmedAt = &now
	o.IncrementVersion()
	
	// 发布订单确认事件
	o.AddDomainEvent(&OrderConfirmedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderConfirmed",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		PatientID:   o.PatientID,
		AttendantID: attendantID,
	})
	
	return nil
}

// Start 开始服务
func (o *Order) Start() error {
	if o.Status != OrderStatusConfirmed {
		return errors.New("订单未确认，不能开始服务")
	}
	
	now := time.Now()
	o.Status = OrderStatusInProgress
	o.StartedAt = &now
	o.IncrementVersion()
	
	// 发布服务开始事件
	o.AddDomainEvent(&OrderStartedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderStarted",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		AttendantID: *o.AttendantID,
	})
	
	return nil
}

// Complete 完成订单
func (o *Order) Complete() error {
	if o.Status != OrderStatusInProgress {
		return errors.New("订单未开始服务，不能完成")
	}
	
	now := time.Now()
	o.Status = OrderStatusCompleted
	o.CompletedAt = &now
	o.IncrementVersion()
	
	// 发布订单完成事件
	o.AddDomainEvent(&OrderCompletedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderCompleted",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		PatientID:   o.PatientID,
		AttendantID: *o.AttendantID,
		TotalPrice:  o.TotalPrice,
	})
	
	return nil
}

// Cancel 取消订单
func (o *Order) Cancel(reason string, cancelledBy string) error {
	if o.Status == OrderStatusCompleted || o.Status == OrderStatusCancelled {
		return errors.New("订单已完成或已取消，不能再次取消")
	}
	
	now := time.Now()
	o.Status = OrderStatusCancelled
	o.CancelReason = reason
	o.CancelledAt = &now
	o.IncrementVersion()
	
	// 发布订单取消事件
	o.AddDomainEvent(&OrderCancelledEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderCancelled",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		PatientID:   o.PatientID,
		AttendantID: o.AttendantID,
		Reason:      reason,
		CancelledBy: cancelledBy,
	})
	
	return nil
}

// Pay 支付成功
func (o *Order) Pay(actualPrice int, paymentID string) error {
	if o.PaymentStatus != PaymentStatusPending {
		return errors.New("订单不是待支付状态")
	}
	
	o.PaymentStatus = PaymentStatusPaid
	o.ActualPrice = actualPrice
	o.IncrementVersion()
	
	// 发布支付成功事件
	o.AddDomainEvent(&PaymentSucceededEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "PaymentSucceeded",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		PatientID:   o.PatientID,
		Amount:      actualPrice,
		PaymentID:   paymentID,
	})
	
	return nil
}

// AddReview 添加评价
func (o *Order) AddReview(rating float64, review string) error {
	if o.Status != OrderStatusCompleted {
		return errors.New("订单未完成，不能评价")
	}
	if rating < 1 || rating > 5 {
		return errors.New("评分必须在1-5之间")
	}
	
	now := time.Now()
	o.Rating = rating
	o.Review = review
	o.ReviewedAt = &now
	o.IncrementVersion()
	
	// 发布订单评价事件
	o.AddDomainEvent(&OrderReviewedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "OrderReviewed",
			OccurredAt:  time.Now(),
			AggregateId: o.ID,
		},
		OrderID:     o.ID,
		AttendantID: *o.AttendantID,
		Rating:      rating,
		Review:      review,
	})
	
	return nil
}

// SetVirtualPhone 设置虚拟号码
func (o *Order) SetVirtualPhone(virtualPhone string) {
	o.VirtualPhone = virtualPhone
	o.UpdatedAt = time.Now()
}

// CanCancel 检查是否可以取消
func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusConfirmed
}

// CanRefund 检查是否可以退款
func (o *Order) CanRefund() bool {
	return o.PaymentStatus == PaymentStatusPaid && 
		   (o.Status == OrderStatusPending || o.Status == OrderStatusCancelled)
}

// IsCompleted 检查是否已完成
func (o *Order) IsCompleted() bool {
	return o.Status == OrderStatusCompleted
}

// generateOrderNo 生成订单号
func generateOrderNo() string {
	return time.Now().Format("20060102150405") + uuid.New().String()[:8]
}