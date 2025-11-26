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

type CreateOrderRequest struct {
	AddressID uint64 `json:"address_id" binding:"required"`
	Remark    string `json:"remark"`
}

// CreateOrder 创建订单
func CreateOrder(c *gin.Context) {

	
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取地址信息
	var address models.UserAddress
	if err := database.DB.Where("id = ? AND user_id = ?", req.AddressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
		return
	}

	// 获取购物车商品
	var cartItems []models.CartItem

	
	if len(cartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 计算订单金额
	var totalAmount float64
	var orderItems []models.OrderItem

	for _, cartItem := range cartItems {
		var product models.Product
		if err := tx.First(&product, cartItem.ProductID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		// 检查库存
		if product.Stock < cartItem.Quantity {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Insufficient stock for product %s", product.Name)})
			return
		}

		subtotal := product.Price * float64(cartItem.Quantity)
		totalAmount += subtotal

		// 创建订单项
		orderItem := models.OrderItem{
			ProductID:    product.ID,
			SKUID:        cartItem.SKUID,
			ProductName:  product.Name,
			ProductImage: product.ImageURLs,
			Price:        product.Price,
			Quantity:     cartItem.Quantity,
			Subtotal:     subtotal,
		}
		orderItems = append(orderItems, orderItem)

		// 更新库存
		product.Stock -= cartItem.Quantity
		product.SalesCount += cartItem.Quantity
		tx.Save(&product)
	}

	// 生成订单号
	orderNo := fmt.Sprintf("ORD%d%d", time.Now().Unix(), userID)

	// 创建订单
		OrderNo:         orderNo,
		UserID:          userID.(uint64),
		TotalAmount:     totalAmount,
		DiscountAmount:  0,
		ShippingFee:     0,
		FinalAmount:     totalAmount,
		ReceiverName:    address.ReceiverName,
		ReceiverPhone:   address.ReceiverPhone,
		ReceiverPhone:  address.ReceiverPhone,
		Status:          0, // 待支付
		PaymentStatus:   0,
		Remark:          req.Remark,
		Remark:         req.Remark,
	}

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// 创建订单项
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
		if err := tx.Create(&orderItems[i]).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order items"})
			return
		}
	}

	// 清空购物车
	tx.Where("user_id = ?", userID).Delete(&models.CartItem{})

	// 提交事务
	tx.Commit()

	c.JSON(http.StatusCreated, order)
}

// GetOrders 获取订单列表
func GetOrders(c *gin.Context) {

	
	var orders []models.Order

	
	// 状态筛选
	if status := c.Query("status"); status != "" {
		statusInt, _ := strconv.Atoi(status)
		query = query.Where("status = ?", statusInt)

	
	query.Order("created_at DESC").Find(&orders)

	c.JSON(http.StatusOK, orders)
}

// GetOrder 获取单个订单
func GetOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")

	
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 获取订单项
	var orderItems []models.OrderItem
	database.DB.Where("order_id = ?", id).Find(&orderItems)

		"order":       order,
		"order":      order,
		"order_items": orderItems,
	})
}

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")

	
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 只能取消待支付或待发货的订单
	if order.Status != 0 && order.Status != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot cancel this order"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()

	// 恢复库存
	var orderItems []models.OrderItem
	tx.Where("order_id = ?", id).Find(&orderItems)

	for _, item := range orderItems {
		var product models.Product
		tx.First(&product, item.ProductID)
		product.Stock += item.Quantity
		product.SalesCount -= item.Quantity
		tx.Save(&product)
	}

	// 更新订单状态
	order.Status = 4 // 已取消
	tx.Save(&order)

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled successfully"})
}
