package repository

import (
	"context"
	"time"
	"zhcare-service/internal/domain/model"
)

// OrderQueryFilter 订单查询过滤器
type OrderQueryFilter struct {
	PatientID   *string              `json:"patient_id"`
	AttendantID *string              `json:"attendant_id"`
	Status      *model.OrderStatus   `json:"status"`
	ServiceType *model.ServiceType   `json:"service_type"`
	StartDate   *time.Time           `json:"start_date"`
	EndDate     *time.Time           `json:"end_date"`
	Hospital    *string              `json:"hospital"`
}

// OrderRepository 订单仓储接口
// @author xiepk
type OrderRepository interface {
	// Save 保存订单（新增或更新）
	Save(ctx context.Context, order *model.Order) error
	
	// FindByID 根据ID查找订单
	FindByID(ctx context.Context, id string) (*model.Order, error)
	
	// FindByOrderNo 根据订单号查找订单
	FindByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)
	
	// FindByPatientID 根据患者ID查找订单列表
	FindByPatientID(ctx context.Context, patientID string, limit, offset int) ([]*model.Order, error)
	
	// FindByAttendantID 根据陪诊师ID查找订单列表
	FindByAttendantID(ctx context.Context, attendantID string, limit, offset int) ([]*model.Order, error)
	
	// FindByStatus 根据状态查找订单列表
	FindByStatus(ctx context.Context, status model.OrderStatus, limit, offset int) ([]*model.Order, error)
	
	// FindPendingOrders 查找待接单的订单
	FindPendingOrders(ctx context.Context, limit, offset int) ([]*model.Order, error)
	
	// FindActiveOrders 查找进行中的订单
	FindActiveOrders(ctx context.Context, limit, offset int) ([]*model.Order, error)
	
	// FindOrdersWithFilter 根据过滤条件查找订单
	FindOrdersWithFilter(ctx context.Context, filter *OrderQueryFilter, limit, offset int) ([]*model.Order, error)
	
	// FindOrdersByDateRange 根据日期范围查找订单
	FindOrdersByDateRange(ctx context.Context, startDate, endDate time.Time, limit, offset int) ([]*model.Order, error)
	
	// FindTodayOrders 查找今日订单
	FindTodayOrders(ctx context.Context, limit, offset int) ([]*model.Order, error)
	
	// CountByStatus 统计指定状态的订单数量
	CountByStatus(ctx context.Context, status model.OrderStatus) (int64, error)
	
	// CountByPatientID 统计患者的订单数量
	CountByPatientID(ctx context.Context, patientID string) (int64, error)
	
	// CountByAttendantID 统计陪诊师的订单数量
	CountByAttendantID(ctx context.Context, attendantID string) (int64, error)
	
	// CountWithFilter 根据过滤条件统计订单数量
	CountWithFilter(ctx context.Context, filter *OrderQueryFilter) (int64, error)
	
	// GetDailyStats 获取每日订单统计
	GetDailyStats(ctx context.Context, startDate, endDate time.Time) (map[string]int64, error)
	
	// GetRevenueStats 获取收入统计
	GetRevenueStats(ctx context.Context, startDate, endDate time.Time) (int64, error)
	
	// Delete 删除订单
	Delete(ctx context.Context, id string) error
	
	// ExistsByOrderNo 检查订单号是否存在
	ExistsByOrderNo(ctx context.Context, orderNo string) (bool, error)
	
	// FindConflictingOrders 查找时间冲突的订单
	FindConflictingOrders(ctx context.Context, attendantID string, serviceDate time.Time, duration int) ([]*model.Order, error)
}