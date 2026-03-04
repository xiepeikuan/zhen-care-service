-- 陪诊服务数据库初始化脚本
-- @author xiepk

-- 创建扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- 设置时区
SET timezone = 'Asia/Shanghai';

-- 创建枚举类型
CREATE TYPE user_type AS ENUM ('patient', 'attendant', 'admin');
CREATE TYPE user_status AS ENUM ('active', 'inactive', 'blocked');
CREATE TYPE gender AS ENUM ('male', 'female', 'unknown');
CREATE TYPE attendant_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');
CREATE TYPE attendant_level AS ENUM ('junior', 'intermediate', 'senior', 'expert');
CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'in_progress', 'completed', 'cancelled');
CREATE TYPE payment_status AS ENUM ('unpaid', 'paid', 'refunded', 'failed');
CREATE TYPE service_type AS ENUM ('outpatient', 'inpatient', 'examination', 'surgery', 'emergency');

-- 创建序列
CREATE SEQUENCE IF NOT EXISTS order_no_seq START 100000;

-- 创建函数：生成订单号
CREATE OR REPLACE FUNCTION generate_order_no() RETURNS TEXT AS $$
BEGIN
    RETURN 'ZH' || TO_CHAR(NOW(), 'YYYYMMDD') || LPAD(nextval('order_no_seq')::TEXT, 6, '0');
END;
$$ LANGUAGE plpgsql;

-- 创建函数：更新时间戳
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 创建索引函数
CREATE OR REPLACE FUNCTION create_indexes() RETURNS VOID AS $$
BEGIN
    -- 用户表索引
    CREATE INDEX IF NOT EXISTS idx_users_open_id ON users(open_id);
    CREATE INDEX IF NOT EXISTS idx_users_union_id ON users(union_id);
    CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);
    CREATE INDEX IF NOT EXISTS idx_users_user_type ON users(user_type);
    CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
    CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
    
    -- 陪诊师表索引
    CREATE INDEX IF NOT EXISTS idx_attendants_user_id ON attendants(user_id);
    CREATE INDEX IF NOT EXISTS idx_attendants_status ON attendants(status);
    CREATE INDEX IF NOT EXISTS idx_attendants_level ON attendants(level);
    CREATE INDEX IF NOT EXISTS idx_attendants_is_online ON attendants(is_online);
    CREATE INDEX IF NOT EXISTS idx_attendants_city ON attendants(city);
    CREATE INDEX IF NOT EXISTS idx_attendants_rating ON attendants(rating);
    
    -- 订单表索引
    CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no);
    CREATE INDEX IF NOT EXISTS idx_orders_patient_id ON orders(patient_id);
    CREATE INDEX IF NOT EXISTS idx_orders_attendant_id ON orders(attendant_id);
    CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
    CREATE INDEX IF NOT EXISTS idx_orders_payment_status ON orders(payment_status);
    CREATE INDEX IF NOT EXISTS idx_orders_service_type ON orders(service_type);
    CREATE INDEX IF NOT EXISTS idx_orders_service_date ON orders(service_date);
    CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
    
    -- 复合索引
    CREATE INDEX IF NOT EXISTS idx_orders_patient_status ON orders(patient_id, status);
    CREATE INDEX IF NOT EXISTS idx_orders_attendant_status ON orders(attendant_id, status);
    CREATE INDEX IF NOT EXISTS idx_orders_date_status ON orders(service_date, status);
END;
$$ LANGUAGE plpgsql;

-- 插入基础数据
INSERT INTO users (id, open_id, nickname, user_type, status, created_at, updated_at) 
VALUES 
    (uuid_generate_v4(), 'admin_openid', '系统管理员', 'admin', 'active', NOW(), NOW())
ON CONFLICT DO NOTHING;

-- 创建触发器函数：订单状态变更日志
CREATE OR REPLACE FUNCTION log_order_status_change() RETURNS TRIGGER AS $$
BEGIN
    IF OLD.status IS DISTINCT FROM NEW.status THEN
        INSERT INTO order_status_logs (order_id, old_status, new_status, changed_at, changed_by)
        VALUES (NEW.id, OLD.status, NEW.status, NOW(), NEW.updated_by);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 创建触发器函数：更新陪诊师统计
CREATE OR REPLACE FUNCTION update_attendant_stats() RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.status = 'completed' THEN
        UPDATE attendants 
        SET 
            total_orders = total_orders + 1,
            total_income = total_income + NEW.total_amount
        WHERE id = NEW.attendant_id;
    ELSIF TG_OP = 'UPDATE' AND OLD.status != 'completed' AND NEW.status = 'completed' THEN
        UPDATE attendants 
        SET 
            total_orders = total_orders + 1,
            total_income = total_income + NEW.total_amount
        WHERE id = NEW.attendant_id;
    ELSIF TG_OP = 'UPDATE' AND OLD.status = 'completed' AND NEW.status != 'completed' THEN
        UPDATE attendants 
        SET 
            total_orders = total_orders - 1,
            total_income = total_income - OLD.total_amount
        WHERE id = OLD.attendant_id;
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- 创建视图：订单统计
CREATE OR REPLACE VIEW order_stats AS
SELECT 
    DATE(created_at) as date,
    COUNT(*) as total_orders,
    COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_orders,
    COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled_orders,
    SUM(CASE WHEN status = 'completed' THEN total_amount ELSE 0 END) as total_revenue
FROM orders
GROUP BY DATE(created_at)
ORDER BY date DESC;

-- 创建视图：陪诊师排行
CREATE OR REPLACE VIEW attendant_ranking AS
SELECT 
    a.id,
    u.nickname,
    a.level,
    a.rating,
    a.total_orders,
    a.total_income,
    RANK() OVER (ORDER BY a.rating DESC, a.total_orders DESC) as rank
FROM attendants a
JOIN users u ON a.user_id = u.id
WHERE a.status = 'approved'
ORDER BY rank;

-- 执行索引创建
SELECT create_indexes();

-- 输出初始化完成信息
DO $$
BEGIN
    RAISE NOTICE '数据库初始化完成！';
    RAISE NOTICE '- 已创建所有枚举类型';
    RAISE NOTICE '- 已创建序列和函数';
    RAISE NOTICE '- 已创建索引';
    RAISE NOTICE '- 已插入基础数据';
    RAISE NOTICE '- 已创建统计视图';
END $$;