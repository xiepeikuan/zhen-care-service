package repository

import (
	"context"
	"zhcare-service/internal/domain/model"
)

// AttendantRepository 陪诊师仓储接口
// @author xiepk
type AttendantRepository interface {
	// Save 保存陪诊师（新增或更新）
	Save(ctx context.Context, attendant *model.Attendant) error
	
	// FindByID 根据ID查找陪诊师
	FindByID(ctx context.Context, id string) (*model.Attendant, error)
	
	// FindByUserID 根据用户ID查找陪诊师
	FindByUserID(ctx context.Context, userID string) (*model.Attendant, error)
	
	// FindByStatus 根据状态查找陪诊师列表
	FindByStatus(ctx context.Context, status model.AttendantStatus, limit, offset int) ([]*model.Attendant, error)
	
	// FindAvailableAttendants 查找可接单的陪诊师
	FindAvailableAttendants(ctx context.Context, limit, offset int) ([]*model.Attendant, error)
	
	// FindOnlineAttendants 查找在线陪诊师
	FindOnlineAttendants(ctx context.Context, limit, offset int) ([]*model.Attendant, error)
	
	// FindByServiceArea 根据服务区域查找陪诊师
	FindByServiceArea(ctx context.Context, area string, limit, offset int) ([]*model.Attendant, error)
	
	// FindTopRatedAttendants 查找评分最高的陪诊师
	FindTopRatedAttendants(ctx context.Context, limit, offset int) ([]*model.Attendant, error)
	
	// CountByStatus 统计指定状态的陪诊师数量
	CountByStatus(ctx context.Context, status model.AttendantStatus) (int64, error)
	
	// CountAvailable 统计可接单的陪诊师数量
	CountAvailable(ctx context.Context) (int64, error)
	
	// Delete 删除陪诊师
	Delete(ctx context.Context, id string) error
	
	// ExistsByUserID 检查用户是否已申请成为陪诊师
	ExistsByUserID(ctx context.Context, userID string) (bool, error)
	
	// ExistsByIDCard 检查身份证号是否已存在
	ExistsByIDCard(ctx context.Context, idCard string) (bool, error)
}