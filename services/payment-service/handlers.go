package main

import (
	"fmt"
	"glang_agent/common/da
	"glang_agent/common/database"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CreatePaymentRequest struct {
	OrderID       uint64 `json:"order_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

// CreatePayment 创建支付
func CreatePayment(c *gin.Context) {

	
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证支付方式
	validMethods := map[string]bool{
		"alipay":  true,
		"wechat":  true,
		"balance": true,
	}
	if !validMethods[req.PaymentMethod] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment method"})
		return
	}

	// 获取订单
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", req.OrderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 检查订单状态
	if order.PaymentStatus == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order already paid"})
		return
	}

	if order.Status == 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order is cancelled"})
		return
	}

	// 生成支付单号
	paymentNo := fmt.Sprintf("PAY%d%d", time.Now().Unix(), userID)

	// 创建支付记录
	payment := models.Payment{
		PaymentNo:     paymentNo,
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		UserID:        userID.(uint64),
		Amount:        order.FinalAmount,
		PaymentMethod: req.PaymentMethod,
		Status:        0, // 待支付
	}

	if err := database.DB.Create(&payment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment"})
		return
	}

	c.JSON(http.StatusCreated, payment)
}

// GetPayment 获取支付信息
func GetPayment(c *gin.Context) {
	userID, _ := c.Get("user_id")

	
	var payment models.Payment
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	c.JSON(http.StatusOK, payment)
}

// ConfirmPayment 确认支付（模拟支付成功）
func ConfirmPayment(c *gin.Context) {
	userID, _ := c.Get("user_id")

	
	var payment models.Payment
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	if payment.Status == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment already confirmed"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()

	// 更新支付状态
	now := time.Now()
	payment.Status = 1 // 已支付
	payment.PaidAt = &now
	payment.TransactionID = fmt.Sprintf("TXN%d", time.Now().Unix())
	tx.Save(&payment)

	// 更新订单状态
	var order models.Order
	tx.First(&order, payment.OrderID)
	order.PaymentStatus = 1
	order.PaymentMethod = payment.PaymentMethod
	order.PaymentTime = &now
	if order.Status == 0 {
		order.Status = 1 // 待发货
	}
	tx.Save(&order)

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Payment confirmed successfully",
		"payment": payment,
	})
}
