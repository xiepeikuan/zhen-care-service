package application

import (
	"context"
	"errors"
	"time"
	"zhcare-service/internal/domain/model"
	"zhcare-service/internal/domain/repository"
	"zhcare-service/internal/domain/service"
)

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	PatientID       string             `json:"patient_id" binding:"required"`
	ServiceType     model.ServiceType  `json:"service_type" binding:"required"`
	Hospital        string             `json:"hospital" binding:"required"`
	Department      string             `json:"department"`
	ServiceDate     time.Time          `json:"service_date" binding:"required"`
	ServiceTime     string             `json:"service_time" binding:"required"`
	Duration        int                `json:"duration" binding:"required,min=1"`
	PatientName     string             `json:"patient_name" binding:"required"`
	PatientPhone    string             `json:"patient_phone" binding:"required"`
	PatientGender   int                `json:"patient_gender"`
	PatientAge      int                `json:"patient_age"`
	HospitalAddress string             `json:"hospital_address"`
	Latitude        float64            `json:"latitude"`
	Longitude       float64            `json:"longitude"`
	Remark          string             `json:"remark"`
}

// OrderResponse 订单响应
type OrderResponse struct {
	ID              string             `json:"id"`
	OrderNo         string             `json:"order_no"`
	PatientID       string             `json:"patient_id"`
	AttendantID     *string            `json:"attendant_id"`
	ServiceType     model.ServiceType  `json:"service_type"`
	Hospital        string             `json:"hospital"`
	Department      string             `json:"department"`
	ServiceDate     time.Time          `json:"service_date"`
	ServiceTime     string             `json:"service_time"`
	Duration        int                `json:"duration"`
	PatientName     string             `json:"patient_name"`
	PatientPhone    string             `json:"patient_phone"`
	Status          model.OrderStatus  `json:"status"`
	PaymentStatus   model.PaymentStatus `json:"payment_status"`
	TotalPrice      int                `json:"total_price"`
	ActualPrice     int                `json:"actual_price"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

// OrderService 订单应用服务
// @author xiepk
type OrderService struct {
	orderRepo      repository.OrderRepository
	userRepo       repository.UserRepository
	attendantRepo  repository.AttendantRepository
	pricingService *service.PricingService
}

// NewOrderService 创建订单应用服务
func NewOrderService(
	orderRepo repository.OrderRepository,
	userRepo repository.UserRepository,
	attendantRepo repository.AttendantRepository,
	pricingService *service.PricingService,
) *OrderService {
	return &OrderService{
		orderRepo:      orderRepo,
		userRepo:       userRepo,
		attendantRepo:  attendantRepo,
		pricingService: pricingService,
	}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*OrderResponse, error) {
	// 验证患者是否存在
	patient, err := s.userRepo.FindByID(ctx, req.PatientID)
	if err != nil {
		return nil, errors.New("患者不存在")
	}
	if !patient.IsActive() {
		return nil, errors.New("患者账户未激活")
	}
	
	// 验证服务时间
	if req.ServiceDate.Before(time.Now()) {
		return nil, errors.New("服务时间不能早于当前时间")
	}
	
	// 计算基础价格
	basePrice, err := s.pricingService.CalculateBasePrice(
		req.ServiceType,
		req.ServiceDate,
		req.ServiceTime,
		req.Duration,
	)
	if err != nil {
		return nil, err
	}
	
	// 创建订单聚合根
	order, err := model.NewOrder(
		req.PatientID,
		req.Hospital,
		req.Department,
		req.PatientName,
		req.PatientPhone,
		req.ServiceType,
		req.ServiceDate,
		req.ServiceTime,
		req.Duration,
		basePrice,
	)
	if err != nil {
		return nil, err
	}
	
	// 设置额外信息
	order.PatientGender = req.PatientGender
	order.PatientAge = req.PatientAge
	order.HospitalAddress = req.HospitalAddress
	order.Latitude = req.Latitude
	order.Longitude = req.Longitude
	order.Remark = req.Remark
	
	// 保存订单
	if err := s.orderRepo.Save(ctx, order); err != nil {
		return nil, err
	}
	
	return s.toOrderResponse(order), nil
}

// ConfirmOrder 陪诊师接单
func (s *OrderService) ConfirmOrder(ctx context.Context, orderID, attendantID string) error {
	// 查找订单
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("订单不存在")
	}
	
	// 验证陪诊师
	attendant, err := s.attendantRepo.FindByID(ctx, attendantID)
	if err != nil {
		return errors.New("陪诊师不存在")
	}
	if !attendant.CanTakeOrder() {
		return errors.New("陪诊师当前不可接单")
	}
	
	// 检查时间冲突
	conflicts, err := s.orderRepo.FindConflictingOrders(ctx, attendantID, order.ServiceDate, order.Duration)
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return errors.New("服务时间冲突，无法接单")
	}
	
	// 重新计算价格（考虑陪诊师经验）
	finalPrice, err := s.pricingService.CalculatePrice(
		order.ServiceType,
		order.ServiceDate,
		order.ServiceTime,
		order.Duration,
		attendant,
	)
	if err != nil {
		return err
	}
	
	// 更新订单价格
	order.TotalPrice = finalPrice
	
	// 确认订单
	if err := order.Confirm(attendantID); err != nil {
		return err
	}
	
	// 保存订单
	return s.orderRepo.Save(ctx, order)
}

// StartOrder 开始服务
func (s *OrderService) StartOrder(ctx context.Context, orderID, attendantID string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("订单不存在")
	}
	
	// 验证陪诊师权限
	if order.AttendantID == nil || *order.AttendantID != attendantID {
		return errors.New("无权限操作此订单")
	}
	
	// 开始服务
	if err := order.Start(); err != nil {
		return err
	}
	
	return s.orderRepo.Save(ctx, order)
}

// CompleteOrder 完成订单
func (s *OrderService) CompleteOrder(ctx context.Context, orderID, attendantID string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("订单不存在")
	}
	
	// 验证陪诊师权限
	if order.AttendantID == nil || *order.AttendantID != attendantID {
		return errors.New("无权限操作此订单")
	}
	
	// 完成订单
	if err := order.Complete(); err != nil {
		return err
	}
	
	// 更新陪诊师统计信息
	attendant, err := s.attendantRepo.FindByID(ctx, attendantID)
	if err == nil {
		attendant.CompleteOrder(5.0) // 默认评分，实际应该等待用户评价
		s.attendantRepo.Save(ctx, attendant)
	}
	
	return s.orderRepo.Save(ctx, order)
}

// CancelOrder 取消订单
func (s *OrderService) CancelOrder(ctx context.Context, orderID, userID, reason string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("订单不存在")
	}
	
	// 验证权限（患者或陪诊师都可以取消）
	canCancel := order.PatientID == userID
	if order.AttendantID != nil {
		attendant, err := s.attendantRepo.FindByUserID(ctx, userID)
		if err == nil && attendant.ID == *order.AttendantID {
			canCancel = true
		}
	}
	
	if !canCancel {
		return errors.New("无权限取消此订单")
	}
	
	// 取消订单
	if err := order.Cancel(reason, userID); err != nil {
		return err
	}
	
	return s.orderRepo.Save(ctx, order)
}

// AddOrderReview 添加订单评价
func (s *OrderService) AddOrderReview(ctx context.Context, orderID, patientID string, rating float64, review string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("订单不存在")
	}
	
	// 验证权限
	if order.PatientID != patientID {
		return errors.New("无权限评价此订单")
	}
	
	// 添加评价
	if err := order.AddReview(rating, review); err != nil {
		return err
	}
	
	// 更新陪诊师评分
	if order.AttendantID != nil {
		attendant, err := s.attendantRepo.FindByID(ctx, *order.AttendantID)
		if err == nil {
			attendant.CompleteOrder(rating)
			s.attendantRepo.Save(ctx, attendant)
		}
	}
	
	return s.orderRepo.Save(ctx, order)
}

// GetOrderByID 根据ID获取订单
func (s *OrderService) GetOrderByID(ctx context.Context, orderID string) (*OrderResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, errors.New("订单不存在")
	}
	
	return s.toOrderResponse(order), nil
}

// GetPatientOrders 获取患者订单列表
func (s *OrderService) GetPatientOrders(ctx context.Context, patientID string, limit, offset int) ([]*OrderResponse, error) {
	orders, err := s.orderRepo.FindByPatientID(ctx, patientID, limit, offset)
	if err != nil {
		return nil, err
	}
	
	responses := make([]*OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = s.toOrderResponse(order)
	}
	
	return responses, nil
}

// GetAttendantOrders 获取陪诊师订单列表
func (s *OrderService) GetAttendantOrders(ctx context.Context, attendantID string, limit, offset int) ([]*OrderResponse, error) {
	orders, err := s.orderRepo.FindByAttendantID(ctx, attendantID, limit, offset)
	if err != nil {
		return nil, err
	}
	
	responses := make([]*OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = s.toOrderResponse(order)
	}
	
	return responses, nil
}

// GetPendingOrders 获取待接单订单列表
func (s *OrderService) GetPendingOrders(ctx context.Context, limit, offset int) ([]*OrderResponse, error) {
	orders, err := s.orderRepo.FindPendingOrders(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	
	responses := make([]*OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = s.toOrderResponse(order)
	}
	
	return responses, nil
}

// toOrderResponse 转换为响应对象
func (s *OrderService) toOrderResponse(order *model.Order) *OrderResponse {
	return &OrderResponse{
		ID:            order.ID,
		OrderNo:       order.OrderNo,
		PatientID:     order.PatientID,
		AttendantID:   order.AttendantID,
		ServiceType:   order.ServiceType,
		Hospital:      order.Hospital,
		Department:    order.Department,
		ServiceDate:   order.ServiceDate,
		ServiceTime:   order.ServiceTime,
		Duration:      order.Duration,
		PatientName:   order.PatientName,
		PatientPhone:  order.PatientPhone,
		Status:        order.Status,
		PaymentStatus: order.PaymentStatus,
		TotalPrice:    order.TotalPrice,
		ActualPrice:   order.ActualPrice,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
	}
}