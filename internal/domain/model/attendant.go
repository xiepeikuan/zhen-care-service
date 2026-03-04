package model

import (
	"errors"
	"time"
	"zhcare-service/internal/domain/event"
	"github.com/google/uuid"
)

// AttendantStatus 陪诊师状态
type AttendantStatus string

const (
	AttendantStatusPending   AttendantStatus = "pending"   // 待审核
	AttendantStatusApproved  AttendantStatus = "approved"  // 已认证
	AttendantStatusRejected  AttendantStatus = "rejected"  // 审核拒绝
	AttendantStatusSuspended AttendantStatus = "suspended" // 暂停服务
)

// AttendantLevel 陪诊师等级
type AttendantLevel string

const (
	AttendantLevelJunior AttendantLevel = "junior" // 初级
	AttendantLevelSenior AttendantLevel = "senior" // 高级
	AttendantLevelExpert AttendantLevel = "expert" // 专家
)

// Attendant 陪诊师聚合根
// @author xiepk
type Attendant struct {
	AggregateRoot
	
	// 关联用户
	UserID string `json:"user_id" gorm:"uniqueIndex;not null"` // 关联的用户ID
	
	// 认证信息
	RealName     string `json:"real_name" gorm:"size:50;not null"`     // 真实姓名
	IDCard       string `json:"id_card" gorm:"size:20;uniqueIndex"`    // 身份证号
	Phone        string `json:"phone" gorm:"size:20;not null"`         // 手机号
	Email        string `json:"email" gorm:"size:100"`                 // 邮箱
	
	// 专业信息
	Hospital     string `json:"hospital" gorm:"size:200"`              // 所属医院
	Department   string `json:"department" gorm:"size:100"`            // 科室
	Title        string `json:"title" gorm:"size:50"`                  // 职称
	Experience   int    `json:"experience" gorm:"default:0"`           // 从业年限
	Specialty    string `json:"specialty" gorm:"size:500"`             // 专业特长
	
	// 服务信息
	Status       AttendantStatus `json:"status" gorm:"type:varchar(20);default:'pending'"` // 状态
	Level        AttendantLevel  `json:"level" gorm:"type:varchar(20);default:'junior'"`   // 等级
	ServiceAreas string          `json:"service_areas" gorm:"size:500"`                    // 服务区域（JSON格式）
	HourlyRate   int             `json:"hourly_rate" gorm:"default:0"`                     // 时薪（分）
	
	// 统计信息
	TotalOrders    int     `json:"total_orders" gorm:"default:0"`    // 总订单数
	CompletedOrders int    `json:"completed_orders" gorm:"default:0"` // 完成订单数
	Rating         float64 `json:"rating" gorm:"default:5.0"`         // 评分
	ReviewCount    int     `json:"review_count" gorm:"default:0"`     // 评价数量
	
	// 状态信息
	IsOnline     bool       `json:"is_online" gorm:"default:false"`    // 是否在线
	LastOnlineAt *time.Time `json:"last_online_at"`                    // 最后在线时间
	
	// 审核信息
	ApprovedAt *time.Time `json:"approved_at"`           // 审核通过时间
	ApprovedBy string     `json:"approved_by" gorm:"size:50"` // 审核人
	RejectReason string   `json:"reject_reason" gorm:"size:500"` // 拒绝原因
}

// NewAttendant 创建新陪诊师
func NewAttendant(userID, realName, idCard, phone string) (*Attendant, error) {
	if userID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if realName == "" {
		return nil, errors.New("真实姓名不能为空")
	}
	if idCard == "" {
		return nil, errors.New("身份证号不能为空")
	}
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	
	attendant := &Attendant{
		AggregateRoot: AggregateRoot{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Version:   1,
		},
		UserID:   userID,
		RealName: realName,
		IDCard:   idCard,
		Phone:    phone,
		Status:   AttendantStatusPending,
		Level:    AttendantLevelJunior,
		Rating:   5.0,
	}
	
	// 发布陪诊师申请事件
	attendant.AddDomainEvent(&AttendantAppliedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "AttendantApplied",
			OccurredAt:  time.Now(),
			AggregateId: attendant.ID,
		},
		AttendantID: attendant.ID,
		UserID:      userID,
		RealName:    realName,
	})
	
	return attendant, nil
}

// Approve 审核通过
func (a *Attendant) Approve(approvedBy string) error {
	if a.Status != AttendantStatusPending {
		return errors.New("只有待审核状态的陪诊师才能审核通过")
	}
	
	now := time.Now()
	a.Status = AttendantStatusApproved
	a.ApprovedAt = &now
	a.ApprovedBy = approvedBy
	a.RejectReason = ""
	a.IncrementVersion()
	
	// 发布陪诊师审核通过事件
	a.AddDomainEvent(&AttendantApprovedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "AttendantApproved",
			OccurredAt:  time.Now(),
			AggregateId: a.ID,
		},
		AttendantID: a.ID,
		UserID:      a.UserID,
		ApprovedBy:  approvedBy,
	})
	
	return nil
}

// Reject 审核拒绝
func (a *Attendant) Reject(reason, rejectedBy string) error {
	if a.Status != AttendantStatusPending {
		return errors.New("只有待审核状态的陪诊师才能审核拒绝")
	}
	
	a.Status = AttendantStatusRejected
	a.RejectReason = reason
	a.IncrementVersion()
	
	// 发布陪诊师审核拒绝事件
	a.AddDomainEvent(&AttendantRejectedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "AttendantRejected",
			OccurredAt:  time.Now(),
			AggregateId: a.ID,
		},
		AttendantID: a.ID,
		UserID:      a.UserID,
		Reason:      reason,
		RejectedBy:  rejectedBy,
	})
	
	return nil
}

// Suspend 暂停服务
func (a *Attendant) Suspend(reason string) error {
	if a.Status != AttendantStatusApproved {
		return errors.New("只有已认证的陪诊师才能暂停服务")
	}
	
	a.Status = AttendantStatusSuspended
	a.IsOnline = false
	a.IncrementVersion()
	
	// 发布陪诊师暂停服务事件
	a.AddDomainEvent(&AttendantSuspendedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "AttendantSuspended",
			OccurredAt:  time.Now(),
			AggregateId: a.ID,
		},
		AttendantID: a.ID,
		UserID:      a.UserID,
		Reason:      reason,
	})
	
	return nil
}

// GoOnline 上线
func (a *Attendant) GoOnline() error {
	if a.Status != AttendantStatusApproved {
		return errors.New("只有已认证的陪诊师才能上线")
	}
	
	a.IsOnline = true
	now := time.Now()
	a.LastOnlineAt = &now
	a.UpdatedAt = now
	
	return nil
}

// GoOffline 下线
func (a *Attendant) GoOffline() {
	a.IsOnline = false
	a.UpdatedAt = time.Now()
}

// UpdateProfile 更新资料
func (a *Attendant) UpdateProfile(hospital, department, title, specialty string, experience int) {
	if hospital != "" {
		a.Hospital = hospital
	}
	if department != "" {
		a.Department = department
	}
	if title != "" {
		a.Title = title
	}
	if specialty != "" {
		a.Specialty = specialty
	}
	if experience >= 0 {
		a.Experience = experience
	}
	a.UpdatedAt = time.Now()
	a.IncrementVersion()
}

// SetHourlyRate 设置时薪
func (a *Attendant) SetHourlyRate(rate int) error {
	if rate < 0 {
		return errors.New("时薪不能为负数")
	}
	
	a.HourlyRate = rate
	a.UpdatedAt = time.Now()
	a.IncrementVersion()
	
	return nil
}

// CompleteOrder 完成订单（更新统计信息）
func (a *Attendant) CompleteOrder(rating float64) {
	a.CompletedOrders++
	a.TotalOrders++
	
	// 更新评分（加权平均）
	if a.ReviewCount == 0 {
		a.Rating = rating
	} else {
		a.Rating = (a.Rating*float64(a.ReviewCount) + rating) / float64(a.ReviewCount+1)
	}
	a.ReviewCount++
	
	a.UpdatedAt = time.Now()
	a.IncrementVersion()
}

// IsAvailable 检查是否可接单
func (a *Attendant) IsAvailable() bool {
	return a.Status == AttendantStatusApproved && a.IsOnline
}

// CanTakeOrder 检查是否能接单
func (a *Attendant) CanTakeOrder() bool {
	return a.IsAvailable()
}