package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email        string    `gorm:"uniqueIndex;size:100;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Phone        string    `gorm:"size:20" json:"phone"`
	RealName     string    `gorm:"size:50" json:"real_name"`
	AvatarURL    string    `gorm:"size:255" json:"avatar_url"`
	Status       int8      `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UserAddress 用户地址模型
type UserAddress struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `gorm:"not null;index" json:"user_id"`
	ReceiverName  string    `gorm:"size:50;not null" json:"receiver_name"`
	ReceiverPhone string    `gorm:"size:20;not null" json:"receiver_phone"`
	Province      string    `gorm:"size:50;not null" json:"province"`
	City          string    `gorm:"size:50;not null" json:"city"`
	District      string    `gorm:"size:50;not null" json:"district"`
	DetailAddress string    `gorm:"size:255;not null" json:"detail_address"`
	IsDefault     int8      `gorm:"default:0" json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Category 分类模型
type Category struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	ParentID  uint64    `gorm:"default:0;index" json:"parent_id"`
	Level     int8      `gorm:"default:1" json:"level"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IconURL   string    `gorm:"size:255" json:"icon_url"`
	Status    int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Product 商品模型
type Product struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string    `gorm:"size:200;not null;index" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	CategoryID    uint64    `gorm:"not null;index" json:"category_id"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	OriginalPrice float64   `gorm:"type:decimal(10,2)" json:"original_price"`
	Stock         int       `gorm:"default:0" json:"stock"`
	SalesCount    int       `gorm:"default:0" json:"sales_count"`
	ImageURLs     string    `gorm:"type:text" json:"image_urls"`
	DetailImages  string    `gorm:"type:text" json:"detail_images"`
	Status        int8      `gorm:"default:1;index" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ProductSKU SKU模型
type ProductSKU struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID  uint64    `gorm:"not null;index" json:"product_id"`
	SKUCode    string    `gorm:"uniqueIndex;size:100;not null" json:"sku_code"`
	Attributes string    `gorm:"type:json" json:"attributes"`
	Price      float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock      int       `gorm:"default:0" json:"stock"`
	ImageURL   string    `gorm:"size:255" json:"image_url"`
	Status     int8      `gorm:"default:1" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CartItem 购物车项模型
type CartItem struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"not null;index" json:"user_id"`
	ProductID uint64    `gorm:"not null" json:"product_id"`
	SKUID     uint64    `json:"sku_id"`
	Quantity  int       `gorm:"default:1;not null" json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Order 订单模型
type Order struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNo         string     `gorm:"uniqueIndex;size:50;not null" json:"order_no"`
	UserID          uint64     `gorm:"not null;index" json:"user_id"`
	TotalAmount     float64    `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	DiscountAmount  float64    `gorm:"type:decimal(10,2);default:0" json:"discount_amount"`
	ShippingFee     float64    `gorm:"type:decimal(10,2);default:0" json:"shipping_fee"`
	FinalAmount     float64    `gorm:"type:decimal(10,2);not null" json:"final_amount"`
	ReceiverName    string     `gorm:"size:50;not null" json:"receiver_name"`
	ReceiverPhone   string     `gorm:"size:20;not null" json:"receiver_phone"`
	ReceiverAddress string     `gorm:"size:500;not null" json:"receiver_address"`
	Status          int8       `gorm:"default:0;index" json:"status"`
	PaymentStatus   int8       `gorm:"default:0" json:"payment_status"`
	PaymentMethod   string     `gorm:"size:20" json:"payment_method"`
	PaymentTime     *time.Time `json:"payment_time"`
	ShippedTime     *time.Time `json:"shipped_time"`
	CompletedTime   *time.Time `json:"completed_time"`
	Remark          string     `gorm:"size:500" json:"remark"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// OrderItem 订单项模型
type OrderItem struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID       uint64    `gorm:"not null;index" json:"order_id"`
	ProductID     uint64    `gorm:"not null" json:"product_id"`
	SKUID         uint64    `json:"sku_id"`
	ProductName   string    `gorm:"size:200;not null" json:"product_name"`
	ProductImage  string    `gorm:"size:255" json:"product_image"`
	SKUAttributes string    `gorm:"type:json" json:"sku_attributes"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Quantity      int       `gorm:"not null" json:"quantity"`
	Subtotal      float64   `gorm:"type:decimal(10,2);not null" json:"subtotal"`
	CreatedAt     time.Time `json:"created_at"`
}

// Payment 支付模型
type Payment struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PaymentNo     string     `gorm:"uniqueIndex;size:50;not null" json:"payment_no"`
	OrderID       uint64     `gorm:"not null;index" json:"order_id"`
	OrderNo       string     `gorm:"size:50;not null" json:"order_no"`
	UserID        uint64     `gorm:"not null;index" json:"user_id"`
	Amount        float64    `gorm:"type:decimal(10,2);not null" json:"amount"`
	PaymentMethod string     `gorm:"size:20;not null" json:"payment_method"`
	Status        int8       `gorm:"default:0" json:"status"`
	TransactionID string     `gorm:"size:100" json:"transaction_id"`
	PaidAt        *time.Time `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
