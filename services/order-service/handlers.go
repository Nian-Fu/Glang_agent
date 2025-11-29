// Package main 订单服务处理函数
// 本文件包含订单相关的所有HTTP处理函数
// 实现了订单的创建、查询、取消等核心业务逻辑
package main

// 导入所需的包
import (
	"fmt"                         // 格式化包，用于字符串格式化
	"glang_agent/common/database" // 数据库包
	"glang_agent/common/models"   // 模型包
	"net/http"                    // HTTP包
	"strconv"                     // 字符串转换包
	"time"                        // 时间包

	"github.com/gin-gonic/gin" // Gin框架
)

// CreateOrderRequest 创建订单的请求结构体
// 用于解析客户端发送的创建订单请求
type CreateOrderRequest struct {
	AddressID uint64 `json:"address_id" binding:"required"` // 收货地址ID，必填
	Remark    string `json:"remark"`                        // 订单备注，可选
}

// CreateOrder 创建订单
// 从用户的购物车创建订单，涉及以下步骤：
// 1. 验证收货地址
// 2. 获取购物车商品
// 3. 检查库存并计算金额
// 4. 创建订单和订单项
// 5. 扣减库存
// 6. 清空购物车
//
// HTTP方法: POST
// 路径: /api/v1/orders
// 需要认证: 是
//
// Go语法说明 - 数据库事务：
// - 事务确保多个数据库操作要么全部成功，要么全部回滚
// - Begin() 开始事务
// - Commit() 提交事务
// - Rollback() 回滚事务
func CreateOrder(c *gin.Context) {
	// 获取当前用户ID
	userID, _ := c.Get("user_id")

	// 解析请求体
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取收货地址信息
	// 验证地址是否存在且属于当前用户
	var address models.UserAddress
	if err := database.DB.Where("id = ? AND user_id = ?", req.AddressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
		return
	}

	// 获取用户购物车中的商品
	var cartItems []models.CartItem
	database.DB.Where("user_id = ?", userID).Find(&cartItems)

	// 检查购物车是否为空
	// Go语法说明：
	// - len() 是内置函数，返回切片、数组、映射、字符串或通道的长度
	if len(cartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// 开始数据库事务
	// 事务保证订单创建过程的原子性
	tx := database.DB.Begin()

	// 使用defer确保在发生panic时回滚事务
	// Go语法说明 - defer：
	// - defer 语句会延迟函数的执行直到外层函数返回
	// - 多个defer按LIFO（后进先出）顺序执行
	// - 常用于资源清理、锁释放、事务回滚等
	//
	// Go语法说明 - recover：
	// - recover() 可以捕获panic，防止程序崩溃
	// - 只能在defer函数中使用
	// - 返回panic的值，如果没有panic返回nil
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 计算订单总金额
	var totalAmount float64
	// 存储订单项
	var orderItems []models.OrderItem

	// 遍历购物车项，验证库存并计算金额
	for _, cartItem := range cartItems {
		// 获取商品信息
		var product models.Product
		if err := tx.First(&product, cartItem.ProductID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		// 检查库存是否充足
		if product.Stock < cartItem.Quantity {
			tx.Rollback()
			// fmt.Sprintf 格式化字符串
			// %s 是字符串占位符
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Insufficient stock for product %s", product.Name)})
			return
		}

		// 计算小计金额
		// Go语法说明：
		// - float64(cartItem.Quantity) 将int转换为float64
		// - Go是强类型语言，不同类型不能直接运算
		subtotal := product.Price * float64(cartItem.Quantity)
		totalAmount += subtotal

		// 创建订单项
		orderItem := models.OrderItem{
			ProductID:    product.ID,
			SKUID:        cartItem.SKUID,
			ProductName:  product.Name,      // 快照商品名称
			ProductImage: product.ImageURLs, // 快照商品图片
			Price:        product.Price,     // 快照商品价格
			Quantity:     cartItem.Quantity,
			Subtotal:     subtotal,
		}
		orderItems = append(orderItems, orderItem)

		// 扣减库存，增加销量
		product.Stock -= cartItem.Quantity
		product.SalesCount += cartItem.Quantity
		tx.Save(&product)
	}

	// 生成订单号
	// 格式：ORD + 时间戳 + 用户ID
	// time.Now().Unix() 返回当前时间的Unix时间戳（秒）
	orderNo := fmt.Sprintf("ORD%d%d", time.Now().Unix(), userID)

	// 创建订单
	// 拼接完整收货地址
	fullAddress := address.Province + address.City + address.District + address.DetailAddress
	order := models.Order{
		OrderNo:         orderNo,
		UserID:          userID.(uint64), // 类型断言
		TotalAmount:     totalAmount,
		DiscountAmount:  0,           // 暂无优惠
		ShippingFee:     0,           // 暂无运费
		FinalAmount:     totalAmount, // 实付金额
		ReceiverName:    address.ReceiverName,
		ReceiverPhone:   address.ReceiverPhone,
		ReceiverAddress: fullAddress,
		Status:          0, // 待支付
		PaymentStatus:   0, // 未支付
		Remark:          req.Remark,
	}

	// 保存订单到数据库
	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// 创建订单项
	// Go语法说明：
	// - for i := range orderItems 遍历切片，i是索引
	// - 使用索引而不是值，因为我们需要修改切片中的元素
	for i := range orderItems {
		orderItems[i].OrderID = order.ID // 设置订单ID
		if err := tx.Create(&orderItems[i]).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order items"})
			return
		}
	}

	// 清空用户购物车
	tx.Where("user_id = ?", userID).Delete(&models.CartItem{})

	// 提交事务
	// 所有操作成功，持久化到数据库
	tx.Commit()

	// 返回创建的订单
	c.JSON(http.StatusCreated, order)
}

// GetOrders 获取订单列表
// 返回当前用户的所有订单，支持按状态筛选
//
// HTTP方法: GET
// 路径: /api/v1/orders
// 查询参数: status - 订单状态筛选（可选）
// 需要认证: 是
func GetOrders(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var orders []models.Order

	// 构建查询
	// GORM的链式调用：每个方法返回修改后的查询对象
	query := database.DB.Where("user_id = ?", userID)

	// 状态筛选
	// c.Query 获取URL查询参数
	if status := c.Query("status"); status != "" {
		// strconv.Atoi 将字符串转换为int
		statusInt, _ := strconv.Atoi(status)
		query = query.Where("status = ?", statusInt)
	}

	// 按创建时间倒序排列（最新的在前）
	// Order 指定排序方式
	query.Order("created_at DESC").Find(&orders)

	c.JSON(http.StatusOK, orders)
}

// GetOrder 获取单个订单详情
// 返回订单信息及其包含的所有订单项
//
// HTTP方法: GET
// 路径: /api/v1/orders/:id
// 需要认证: 是
func GetOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	// 从URL路径获取订单ID
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询订单
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 查询订单项
	var orderItems []models.OrderItem
	database.DB.Where("order_id = ?", id).Find(&orderItems)

	// 返回订单和订单项
	// gin.H 是 map[string]interface{} 的别名
	c.JSON(http.StatusOK, gin.H{
		"order":       order,
		"order_items": orderItems,
	})
}

// CancelOrder 取消订单
// 只能取消待支付或待发货状态的订单
// 取消后会恢复商品库存
//
// HTTP方法: PUT
// 路径: /api/v1/orders/:id/cancel
// 需要认证: 是
//
// 业务规则：
// - 只有状态为0（待支付）或1（待发货）的订单可以取消
// - 取消订单需要恢复商品库存
// - 取消订单需要减少商品销量
func CancelOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询订单
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 检查订单状态
	// 只能取消待支付(0)或待发货(1)的订单
	if order.Status != 0 && order.Status != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot cancel this order"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()

	// 恢复库存
	// 获取订单项
	var orderItems []models.OrderItem
	tx.Where("order_id = ?", id).Find(&orderItems)

	// 遍历订单项，恢复每个商品的库存
	for _, item := range orderItems {
		var product models.Product
		tx.First(&product, item.ProductID)
		product.Stock += item.Quantity      // 恢复库存
		product.SalesCount -= item.Quantity // 减少销量
		tx.Save(&product)
	}

	// 更新订单状态为已取消
	order.Status = 4 // 已取消
	tx.Save(&order)

	// 提交事务
	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled successfully"})
}
