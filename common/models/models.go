// Package models 模型包
// 该包定义了所有数据库表对应的结构体模型
// 使用GORM标签（tag）来定义字段的数据库映射规则
// 使用JSON标签来定义字段的JSON序列化规则
package models

// 导入时间包，用于时间类型字段
import (
	"time" // Go标准库，提供时间相关的类型和函数
)

// User 用户模型
// 对应数据库中的users表
//
// Go语法说明 - 结构体标签（Struct Tags）：
// - 标签是跟在字段类型后面的字符串，用反引号包围
// - 标签格式：`key1:"value1" key2:"value2"`
// - 不同的库会读取不同的标签key
//
// GORM标签说明：
// - primaryKey: 设置为主键
// - autoIncrement: 自动递增
// - uniqueIndex: 创建唯一索引
// - size:N: 设置字段长度
// - not null: 非空约束
// - default:X: 设置默认值
// - type:X: 指定数据库列类型
// - index: 创建普通索引
//
// JSON标签说明：
// - json:"field_name": 指定JSON序列化时的字段名
// - json:"-": 序列化时忽略该字段（如密码）
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`           // 用户ID，主键，自增
	Username     string    `gorm:"uniqueIndex;size:50;not null" json:"username"` // 用户名，唯一索引，最大50字符
	Email        string    `gorm:"uniqueIndex;size:100;not null" json:"email"`   // 邮箱，唯一索引，最大100字符
	PasswordHash string    `gorm:"size:255;not null" json:"-"`                   // 密码哈希，不输出到JSON
	Phone        string    `gorm:"size:20" json:"phone"`                         // 手机号
	RealName     string    `gorm:"size:50" json:"real_name"`                     // 真实姓名
	AvatarURL    string    `gorm:"size:255" json:"avatar_url"`                   // 头像URL
	Status       int8      `gorm:"default:1" json:"status"`                      // 状态：1-正常，0-禁用
	CreatedAt    time.Time `json:"created_at"`                                   // 创建时间，GORM自动管理
	UpdatedAt    time.Time `json:"updated_at"`                                   // 更新时间，GORM自动管理
}

// UserAddress 用户地址模型
// 对应数据库中的user_addresses表
// 一个用户可以有多个收货地址（一对多关系）
type UserAddress struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`      // 地址ID
	UserID        uint64    `gorm:"not null;index" json:"user_id"`           // 关联的用户ID，创建索引加速查询
	ReceiverName  string    `gorm:"size:50;not null" json:"receiver_name"`   // 收货人姓名
	ReceiverPhone string    `gorm:"size:20;not null" json:"receiver_phone"`  // 收货人电话
	Province      string    `gorm:"size:50;not null" json:"province"`        // 省份
	City          string    `gorm:"size:50;not null" json:"city"`            // 城市
	District      string    `gorm:"size:50;not null" json:"district"`        // 区县
	DetailAddress string    `gorm:"size:255;not null" json:"detail_address"` // 详细地址
	IsDefault     int8      `gorm:"default:0" json:"is_default"`             // 是否默认地址：1-是，0-否
	CreatedAt     time.Time `json:"created_at"`                              // 创建时间
	UpdatedAt     time.Time `json:"updated_at"`                              // 更新时间
}

// Category 分类模型
// 对应数据库中的categories表
// 支持多级分类（通过ParentID实现树形结构）
type Category struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"` // 分类ID
	Name      string    `gorm:"size:100;not null" json:"name"`      // 分类名称
	ParentID  uint64    `gorm:"default:0;index" json:"parent_id"`   // 父分类ID，0表示顶级分类
	Level     int8      `gorm:"default:1" json:"level"`             // 分类层级：1-一级，2-二级，3-三级
	SortOrder int       `gorm:"default:0" json:"sort_order"`        // 排序顺序，数字越小越靠前
	IconURL   string    `gorm:"size:255" json:"icon_url"`           // 分类图标URL
	Status    int8      `gorm:"default:1" json:"status"`            // 状态：1-启用，0-禁用
	CreatedAt time.Time `json:"created_at"`                         // 创建时间
	UpdatedAt time.Time `json:"updated_at"`                         // 更新时间
}

// Product 商品模型
// 对应数据库中的products表
// 存储商品的基本信息
type Product struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`       // 商品ID
	Name          string    `gorm:"size:200;not null;index" json:"name"`      // 商品名称，创建索引支持搜索
	Description   string    `gorm:"type:text" json:"description"`             // 商品描述，使用text类型存储长文本
	CategoryID    uint64    `gorm:"not null;index" json:"category_id"`        // 所属分类ID
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"` // 商品价格，decimal(10,2)表示最多10位数，2位小数
	OriginalPrice float64   `gorm:"type:decimal(10,2)" json:"original_price"` // 原价（用于显示划线价）
	Stock         int       `gorm:"default:0" json:"stock"`                   // 库存数量
	SalesCount    int       `gorm:"default:0" json:"sales_count"`             // 销量统计
	ImageURLs     string    `gorm:"type:text" json:"image_urls"`              // 商品图片URLs（JSON数组字符串）
	DetailImages  string    `gorm:"type:text" json:"detail_images"`           // 详情图片URLs
	Status        int8      `gorm:"default:1;index" json:"status"`            // 状态：1-上架，0-下架
	CreatedAt     time.Time `json:"created_at"`                               // 创建时间
	UpdatedAt     time.Time `json:"updated_at"`                               // 更新时间
}

// ProductSKU SKU模型（Stock Keeping Unit - 库存量单位）
// 对应数据库中的product_skus表
// SKU用于管理商品的不同规格（如颜色、尺寸的组合）
// 例如：一件T恤可能有红色S码、红色M码、蓝色S码等多个SKU
type ProductSKU struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`            // SKU ID
	ProductID  uint64    `gorm:"not null;index" json:"product_id"`              // 所属商品ID
	SKUCode    string    `gorm:"uniqueIndex;size:100;not null" json:"sku_code"` // SKU编码，唯一标识
	Attributes string    `gorm:"type:json" json:"attributes"`                   // 规格属性（JSON格式，如{"color":"红色","size":"M"}）
	Price      float64   `gorm:"type:decimal(10,2);not null" json:"price"`      // SKU价格（可能与商品基础价格不同）
	Stock      int       `gorm:"default:0" json:"stock"`                        // SKU库存
	ImageURL   string    `gorm:"size:255" json:"image_url"`                     // SKU对应的图片
	Status     int8      `gorm:"default:1" json:"status"`                       // 状态：1-启用，0-禁用
	CreatedAt  time.Time `json:"created_at"`                                    // 创建时间
	UpdatedAt  time.Time `json:"updated_at"`                                    // 更新时间
}

// CartItem 购物车项模型
// 对应数据库中的cart_items表
// 存储用户添加到购物车的商品信息
type CartItem struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"` // 购物车项ID
	UserID    uint64    `gorm:"not null;index" json:"user_id"`      // 用户ID，创建索引便于查询用户的购物车
	ProductID uint64    `gorm:"not null" json:"product_id"`         // 商品ID
	SKUID     uint64    `json:"sku_id"`                             // SKU ID（可选，如果商品有多规格）
	Quantity  int       `gorm:"default:1;not null" json:"quantity"` // 购买数量
	CreatedAt time.Time `json:"created_at"`                         // 添加时间
	UpdatedAt time.Time `json:"updated_at"`                         // 更新时间
}

// Order 订单模型
// 对应数据库中的orders表
// 存储订单的主要信息
//
// 订单状态说明：
// - 0: 待支付
// - 1: 待发货（已支付）
// - 2: 待收货（已发货）
// - 3: 已完成
// - 4: 已取消
type Order struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`                  // 订单ID
	OrderNo         string     `gorm:"uniqueIndex;size:50;not null" json:"order_no"`        // 订单编号，唯一
	UserID          uint64     `gorm:"not null;index" json:"user_id"`                       // 用户ID
	TotalAmount     float64    `gorm:"type:decimal(10,2);not null" json:"total_amount"`     // 订单总金额
	DiscountAmount  float64    `gorm:"type:decimal(10,2);default:0" json:"discount_amount"` // 优惠金额
	ShippingFee     float64    `gorm:"type:decimal(10,2);default:0" json:"shipping_fee"`    // 运费
	FinalAmount     float64    `gorm:"type:decimal(10,2);not null" json:"final_amount"`     // 实付金额
	ReceiverName    string     `gorm:"size:50;not null" json:"receiver_name"`               // 收货人姓名
	ReceiverPhone   string     `gorm:"size:20;not null" json:"receiver_phone"`              // 收货人电话
	ReceiverAddress string     `gorm:"size:500;not null" json:"receiver_address"`           // 收货地址
	Status          int8       `gorm:"default:0;index" json:"status"`                       // 订单状态
	PaymentStatus   int8       `gorm:"default:0" json:"payment_status"`                     // 支付状态：0-未支付，1-已支付
	PaymentMethod   string     `gorm:"size:20" json:"payment_method"`                       // 支付方式
	PaymentTime     *time.Time `json:"payment_time"`                                        // 支付时间（指针类型，可为null）
	ShippedTime     *time.Time `json:"shipped_time"`                                        // 发货时间
	CompletedTime   *time.Time `json:"completed_time"`                                      // 完成时间
	Remark          string     `gorm:"size:500" json:"remark"`                              // 订单备注
	CreatedAt       time.Time  `json:"created_at"`                                          // 创建时间
	UpdatedAt       time.Time  `json:"updated_at"`                                          // 更新时间
}

// OrderItem 订单项模型
// 对应数据库中的order_items表
// 存储订单中每个商品的详细信息
// 一个订单可以包含多个订单项（一对多关系）
type OrderItem struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`          // 订单项ID
	OrderID       uint64    `gorm:"not null;index" json:"order_id"`              // 所属订单ID
	ProductID     uint64    `gorm:"not null" json:"product_id"`                  // 商品ID
	SKUID         uint64    `json:"sku_id"`                                      // SKU ID
	ProductName   string    `gorm:"size:200;not null" json:"product_name"`       // 商品名称（快照，防止商品信息变更）
	ProductImage  string    `gorm:"size:255" json:"product_image"`               // 商品图片（快照）
	SKUAttributes string    `gorm:"type:json" json:"sku_attributes"`             // SKU属性（快照）
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`    // 商品单价（快照）
	Quantity      int       `gorm:"not null" json:"quantity"`                    // 购买数量
	Subtotal      float64   `gorm:"type:decimal(10,2);not null" json:"subtotal"` // 小计金额
	CreatedAt     time.Time `json:"created_at"`                                  // 创建时间
}

// Payment 支付模型
// 对应数据库中的payments表
// 存储支付记录信息
//
// 支付状态说明：
// - 0: 待支付
// - 1: 已支付
// - 2: 支付失败
// - 3: 已退款
type Payment struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`             // 支付ID
	PaymentNo     string     `gorm:"uniqueIndex;size:50;not null" json:"payment_no"` // 支付单号，唯一
	OrderID       uint64     `gorm:"not null;index" json:"order_id"`                 // 关联订单ID
	OrderNo       string     `gorm:"size:50;not null" json:"order_no"`               // 关联订单编号
	UserID        uint64     `gorm:"not null;index" json:"user_id"`                  // 用户ID
	Amount        float64    `gorm:"type:decimal(10,2);not null" json:"amount"`      // 支付金额
	PaymentMethod string     `gorm:"size:20;not null" json:"payment_method"`         // 支付方式：alipay/wechat/balance
	Status        int8       `gorm:"default:0" json:"status"`                        // 支付状态
	TransactionID string     `gorm:"size:100" json:"transaction_id"`                 // 第三方交易号
	PaidAt        *time.Time `json:"paid_at"`                                        // 实际支付时间
	CreatedAt     time.Time  `json:"created_at"`                                     // 创建时间
	UpdatedAt     time.Time  `json:"updated_at"`                                     // 更新时间
}
