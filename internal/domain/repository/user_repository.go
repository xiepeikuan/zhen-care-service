package repository

import (
	"context"
	"zhcare-service/internal/domain/model"
)

// UserRepository 用户仓储接口
// @author xiepk
type UserRepository interface {
	// Save 保存用户（新增或更新）
	Save(ctx context.Context, user *model.User) error
	
	// FindByID 根据ID查找用户
	FindByID(ctx context.Context, id string) (*model.User, error)
	
	// FindByOpenID 根据OpenID查找用户
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	
	// FindByPhone 根据手机号查找用户
	FindByPhone(ctx context.Context, phone string) (*model.User, error)
	
	// FindByUserType 根据用户类型查找用户列表
	FindByUserType(ctx context.Context, userType model.UserType, limit, offset int) ([]*model.User, error)
	
	// FindActiveUsers 查找活跃用户
	FindActiveUsers(ctx context.Context, limit, offset int) ([]*model.User, error)
	
	// CountByUserType 统计指定类型的用户数量
	CountByUserType(ctx context.Context, userType model.UserType) (int64, error)
	
	// Delete 删除用户
	Delete(ctx context.Context, id string) error
	
	// ExistsByOpenID 检查OpenID是否存在
	ExistsByOpenID(ctx context.Context, openID string) (bool, error)
	
	// ExistsByPhone 检查手机号是否存在
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
}