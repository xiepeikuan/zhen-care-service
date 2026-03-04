package service

import (
	"errors"
	"time"
	"zhcare-service/internal/domain/model"
)

// PricingRule 定价规则
type PricingRule struct {
	ServiceType    model.ServiceType `json:"service_type"`    // 服务类型
	BasePrice      int               `json:"base_price"`      // 基础价格（分/小时）
	WeekendRate    float64           `json:"weekend_rate"`    // 周末加价比例
	HolidayRate    float64           `json:"holiday_rate"`    // 节假日加价比例
	NightRate      float64           `json:"night_rate"`      // 夜间加价比例（18:00-08:00）
	UrgentRate     float64           `json:"urgent_rate"`     // 紧急加价比例（2小时内）
	ExperienceRate float64           `json:"experience_rate"` // 经验加价比例（每年）
}

// PricingService 定价领域服务
// @author xiepk
type PricingService struct {
	rules []PricingRule
}

// NewPricingService 创建定价服务
func NewPricingService() *PricingService {
	// 默认定价规则
	rules := []PricingRule{
		{
			ServiceType:    model.ServiceTypeAccompany,
			BasePrice:      8000, // 80元/小时
			WeekendRate:    1.2,  // 周末加价20%
			HolidayRate:    1.5,  // 节假日加价50%
			NightRate:      1.3,  // 夜间加价30%
			UrgentRate:     1.5,  // 紧急加价50%
			ExperienceRate: 0.05, // 每年经验加价5%
		},
		{
			ServiceType:    model.ServiceTypeQueue,
			BasePrice:      5000, // 50元/小时
			WeekendRate:    1.1,
			HolidayRate:    1.3,
			NightRate:      1.2,
			UrgentRate:     1.3,
			ExperienceRate: 0.03,
		},
		{
			ServiceType:    model.ServiceTypePickup,
			BasePrice:      3000, // 30元/小时
			WeekendRate:    1.1,
			HolidayRate:    1.2,
			NightRate:      1.1,
			UrgentRate:     1.2,
			ExperienceRate: 0.02,
		},
	}
	
	return &PricingService{rules: rules}
}

// CalculatePrice 计算订单价格
func (ps *PricingService) CalculatePrice(
	serviceType model.ServiceType,
	serviceDate time.Time,
	serviceTime string,
	duration int,
	attendant *model.Attendant,
) (int, error) {
	if duration <= 0 {
		return 0, errors.New("服务时长必须大于0")
	}
	
	// 获取定价规则
	rule, err := ps.getRuleByServiceType(serviceType)
	if err != nil {
		return 0, err
	}
	
	// 基础价格
	basePrice := float64(rule.BasePrice * duration)
	
	// 时间加价
	timeMultiplier := ps.calculateTimeMultiplier(rule, serviceDate, serviceTime)
	
	// 陪诊师经验加价
	experienceMultiplier := ps.calculateExperienceMultiplier(rule, attendant)
	
	// 紧急加价
	urgentMultiplier := ps.calculateUrgentMultiplier(rule, serviceDate)
	
	// 计算最终价格
	finalPrice := basePrice * timeMultiplier * experienceMultiplier * urgentMultiplier
	
	return int(finalPrice), nil
}

// CalculateBasePrice 计算基础价格（不考虑陪诊师因素）
func (ps *PricingService) CalculateBasePrice(
	serviceType model.ServiceType,
	serviceDate time.Time,
	serviceTime string,
	duration int,
) (int, error) {
	return ps.CalculatePrice(serviceType, serviceDate, serviceTime, duration, nil)
}

// GetServiceTypeBasePrice 获取服务类型基础价格
func (ps *PricingService) GetServiceTypeBasePrice(serviceType model.ServiceType) (int, error) {
	rule, err := ps.getRuleByServiceType(serviceType)
	if err != nil {
		return 0, err
	}
	return rule.BasePrice, nil
}

// getRuleByServiceType 根据服务类型获取定价规则
func (ps *PricingService) getRuleByServiceType(serviceType model.ServiceType) (*PricingRule, error) {
	for _, rule := range ps.rules {
		if rule.ServiceType == serviceType {
			return &rule, nil
		}
	}
	return nil, errors.New("未找到对应的定价规则")
}

// calculateTimeMultiplier 计算时间加价倍数
func (ps *PricingService) calculateTimeMultiplier(rule *PricingRule, serviceDate time.Time, serviceTime string) float64 {
	multiplier := 1.0
	
	// 周末加价
	if ps.isWeekend(serviceDate) {
		multiplier *= rule.WeekendRate
	}
	
	// 节假日加价（这里简化处理，实际应该查询节假日数据库）
	if ps.isHoliday(serviceDate) {
		multiplier *= rule.HolidayRate
	}
	
	// 夜间加价
	if ps.isNightTime(serviceTime) {
		multiplier *= rule.NightRate
	}
	
	return multiplier
}

// calculateExperienceMultiplier 计算经验加价倍数
func (ps *PricingService) calculateExperienceMultiplier(rule *PricingRule, attendant *model.Attendant) float64 {
	if attendant == nil {
		return 1.0
	}
	
	// 根据从业年限计算加价
	experienceBonus := float64(attendant.Experience) * rule.ExperienceRate
	return 1.0 + experienceBonus
}

// calculateUrgentMultiplier 计算紧急加价倍数
func (ps *PricingService) calculateUrgentMultiplier(rule *PricingRule, serviceDate time.Time) float64 {
	now := time.Now()
	timeDiff := serviceDate.Sub(now)
	
	// 如果服务时间在2小时内，按紧急订单处理
	if timeDiff <= 2*time.Hour && timeDiff > 0 {
		return rule.UrgentRate
	}
	
	return 1.0
}

// isWeekend 判断是否为周末
func (ps *PricingService) isWeekend(date time.Time) bool {
	weekday := date.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// isHoliday 判断是否为节假日（简化实现）
func (ps *PricingService) isHoliday(date time.Time) bool {
	// 这里简化处理，实际应该查询节假日数据库
	// 可以集成第三方节假日API或维护节假日配置
	return false
}

// isNightTime 判断是否为夜间时段
func (ps *PricingService) isNightTime(serviceTime string) bool {
	// 简化处理，假设serviceTime格式为"HH:MM"
	// 夜间时段定义为18:00-08:00
	if len(serviceTime) >= 5 {
		hour := serviceTime[:2]
		return hour >= "18" || hour < "08"
	}
	return false
}