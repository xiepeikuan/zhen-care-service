package model

import (
	"errors"
	"time"
	"zhcare-service/internal/domain/event"
	"github.com/google/uuid"
)

// UserType 用户类型
type UserType string

const (
	UserTypePatient   UserType = "patient"   // 患者
	UserTypeAttendant UserType = "attendant" // 陪诊师
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"   // 激活
	UserStatusInactive UserStatus = "inactive" // 未激活
	UserStatusBlocked  UserStatus = "blocked"  // 封禁
)

// User 用户聚合根
// @author xiepk
type User struct {
	AggregateRoot
	
	// 基本信息
	OpenID    string     `json:"open_id" gorm:"uniqueIndex;not null"` // 微信OpenID
	UnionID   string     `json:"union_id" gorm:"index"`               // 微信UnionID
	Nickname  string     `json:"nickname" gorm:"size:100"`            // 昵称
	Avatar    string     `json:"avatar" gorm:"size:500"`              // 头像URL
	Phone     string     `json:"phone" gorm:"size:20;index"`          // 手机号
	Gender    int        `json:"gender" gorm:"default:0"`             // 性别：0未知，1男，2女
	
	// 业务信息
	UserType  UserType   `json:"user_type" gorm:"type:varchar(20);not null"` // 用户类型
	Status    UserStatus `json:"status" gorm:"type:varchar(20);default:'inactive'"` // 用户状态
	LastLogin *time.Time `json:"last_login"`                          // 最后登录时间
	
	// 扩展信息
	City     string `json:"city" gorm:"size:50"`      // 城市
	Province string `json:"province" gorm:"size:50"`  // 省份
	Country  string `json:"country" gorm:"size:50"`   // 国家
}

// NewUser 创建新用户
func NewUser(openID, unionID, nickname, avatar string, userType UserType) (*User, error) {
	if openID == "" {
		return nil, errors.New("OpenID不能为空")
	}
	
	user := &User{
		AggregateRoot: AggregateRoot{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Version:   1,
		},
		OpenID:   openID,
		UnionID:  unionID,
		Nickname: nickname,
		Avatar:   avatar,
		UserType: userType,
		Status:   UserStatusInactive,
	}
	
	// 发布用户注册事件
	user.AddDomainEvent(&UserRegisteredEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "UserRegistered",
			OccurredAt:  time.Now(),
			AggregateId: user.ID,
		},
		UserID:   user.ID,
		OpenID:   openID,
		UserType: string(userType),
	})
	
	return user, nil
}

// Activate 激活用户
func (u *User) Activate() error {
	if u.Status == UserStatusBlocked {
		return errors.New("被封禁的用户无法激活")
	}
	
	u.Status = UserStatusActive
	u.IncrementVersion()
	
	// 发布用户激活事件
	u.AddDomainEvent(&UserActivatedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "UserActivated",
			OccurredAt:  time.Now(),
			AggregateId: u.ID,
		},
		UserID: u.ID,
	})
	
	return nil
}

// Block 封禁用户
func (u *User) Block(reason string) error {
	if u.Status == UserStatusBlocked {
		return errors.New("用户已被封禁")
	}
	
	u.Status = UserStatusBlocked
	u.IncrementVersion()
	
	// 发布用户封禁事件
	u.AddDomainEvent(&UserBlockedEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "UserBlocked",
			OccurredAt:  time.Now(),
			AggregateId: u.ID,
		},
		UserID: u.ID,
		Reason: reason,
	})
	
	return nil
}

// UpdateProfile 更新用户资料
func (u *User) UpdateProfile(nickname, avatar, phone string) {
	if nickname != "" {
		u.Nickname = nickname
	}
	if avatar != "" {
		u.Avatar = avatar
	}
	if phone != "" {
		u.Phone = phone
	}
	u.UpdatedAt = time.Now()
	u.IncrementVersion()
}

// RecordLogin 记录登录
func (u *User) RecordLogin() {
	now := time.Now()
	u.LastLogin = &now
	u.UpdatedAt = now
	
	// 发布用户登录事件
	u.AddDomainEvent(&UserLoggedInEvent{
		BaseDomainEvent: event.BaseDomainEvent{
			ID:          uuid.New().String(),
			Type:        "UserLoggedIn",
			OccurredAt:  time.Now(),
			AggregateId: u.ID,
		},
		UserID: u.ID,
	})
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsBlocked 检查用户是否被封禁
func (u *User) IsBlocked() bool {
	return u.Status == UserStatusBlocked
}