// Package main 支付服务处理函数
// 本文件包含支付相关的所有HTTP处理函数
// 实现了支付单的创建、查询和确认功能
//
// 注意：这是一个模拟支付实现，实际生产环境需要对接真实的支付网关
package main

// 导入所需的包
import (
	"fmt"                         // 格式化包
	"glang_agent/common/database" // 数据库包
	"glang_agent/common/models"   // 模型包
	"net/http"                    // HTTP包
	"strconv"                     // 字符串转换包
	"time"                        // 时间包

	"github.com/gin-gonic/gin" // Gin框架
)

// CreatePaymentRequest 创建支付的请求结构体
type CreatePaymentRequest struct {
	OrderID       uint64 `json:"order_id" binding:"required"`       // 订单ID，必填
	PaymentMethod string `json:"payment_method" binding:"required"` // 支付方式，必填
}

// CreatePayment 创建支付单
// 为指定订单创建支付记录
//
// HTTP方法: POST
// 路径: /api/v1/payments
// 需要认证: 是
//
// 业务流程：
// 1. 验证支付方式是否有效
// 2. 验证订单是否存在且属于当前用户
// 3. 检查订单是否已支付或已取消
// 4. 创建支付记录
//
// Go语法说明 - map：
// - map 是Go的内置映射类型，类似其他语言的字典或哈希表
// - 声明：map[KeyType]ValueType
// - 初始化：map[string]bool{"key": true}
// - 访问：value := m[key]
// - 检查存在：value, ok := m[key]
func CreatePayment(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 解析请求体
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证支付方式
	// 使用map作为集合来检查有效值
	// Go语法说明：
	// - map[string]bool 可以用作集合
	// - 键存在且值为true表示元素在集合中
	validMethods := map[string]bool{
		"alipay":  true, // 支付宝
		"wechat":  true, // 微信支付
		"balance": true, // 余额支付
	}
	// 检查支付方式是否有效
	// Go语法说明：
	// - !validMethods[req.PaymentMethod] 如果key不存在返回false
	if !validMethods[req.PaymentMethod] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment method"})
		return
	}

	// 获取订单信息
	// 验证订单存在且属于当前用户
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", req.OrderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 检查订单支付状态
	// PaymentStatus == 1 表示已支付
	if order.PaymentStatus == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order already paid"})
		return
	}

	// 检查订单是否已取消
	// Status == 4 表示已取消
	if order.Status == 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order is cancelled"})
		return
	}

	// 生成支付单号
	// 格式：PAY + 时间戳 + 用户ID
	paymentNo := fmt.Sprintf("PAY%d%d", time.Now().Unix(), userID)

	// 创建支付记录
	payment := models.Payment{
		PaymentNo:     paymentNo,
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		UserID:        userID.(uint64),
		Amount:        order.FinalAmount, // 支付金额等于订单实付金额
		PaymentMethod: req.PaymentMethod,
		Status:        0, // 待支付
	}

	// 保存到数据库
	if err := database.DB.Create(&payment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment"})
		return
	}

	// 返回创建的支付单
	c.JSON(http.StatusCreated, payment)
}

// GetPayment 获取支付信息
// 查询指定支付单的详细信息
//
// HTTP方法: GET
// 路径: /api/v1/payments/:id
// 需要认证: 是
func GetPayment(c *gin.Context) {
	userID, _ := c.Get("user_id")
	// 从URL路径获取支付单ID
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询支付单
	var payment models.Payment
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	c.JSON(http.StatusOK, payment)
}

// ConfirmPayment 确认支付
// 模拟支付成功的回调处理
// 在实际生产环境中，这个接口应该由支付网关调用
//
// HTTP方法: POST
// 路径: /api/v1/payments/:id/confirm
// 需要认证: 是
//
// 业务流程：
// 1. 验证支付单存在
// 2. 检查是否已支付
// 3. 更新支付状态为已支付
// 4. 更新订单支付状态和状态
//
// Go语法说明 - 指针和时间：
// - *time.Time 是时间类型的指针
// - 使用指针可以表示"空"值（nil），普通time.Time不能为空
// - &now 获取变量的地址（指针）
func ConfirmPayment(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询支付单
	var payment models.Payment
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// 检查是否已支付
	if payment.Status == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment already confirmed"})
		return
	}

	// 开始事务
	// 支付确认涉及多表更新，需要事务保证一致性
	tx := database.DB.Begin()

	// 获取当前时间
	now := time.Now()

	// 更新支付状态
	payment.Status = 1                                              // 已支付
	payment.PaidAt = &now                                           // 支付时间（使用指针）
	payment.TransactionID = fmt.Sprintf("TXN%d", time.Now().Unix()) // 模拟交易号
	tx.Save(&payment)

	// 更新订单状态
	var order models.Order
	tx.First(&order, payment.OrderID)
	order.PaymentStatus = 1                     // 已支付
	order.PaymentMethod = payment.PaymentMethod // 记录支付方式
	order.PaymentTime = &now                    // 支付时间
	// 如果订单状态是待支付，更新为待发货
	if order.Status == 0 {
		order.Status = 1 // 待发货
	}
	tx.Save(&order)

	// 提交事务
	tx.Commit()

	// 返回成功信息
	c.JSON(http.StatusOK, gin.H{
		"message": "Payment confirmed successfully",
		"payment": payment,
	})
}
