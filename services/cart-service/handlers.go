// Package main 购物车服务处理函数
// 本文件包含购物车相关的所有HTTP处理函数
package main

// 导入所需的包
import (
	"glang_agent/common/database" // 数据库包
	"glang_agent/common/models"   // 模型包
	"net/http"                    // HTTP状态码
	"strconv"                     // 字符串转换包

	"github.com/gin-gonic/gin" // Gin框架
)

// AddToCartRequest 添加到购物车的请求结构体
// 用于解析客户端发送的JSON请求体
//
// Go语法说明 - 结构体标签：
// - binding:"required" 表示该字段必填，Gin会自动验证
// - binding:"required,min=1" 表示必填且最小值为1
// - 如果验证失败，ShouldBindJSON会返回错误
type AddToCartRequest struct {
	ProductID uint64 `json:"product_id" binding:"required"`     // 商品ID，必填
	SKUID     uint64 `json:"sku_id"`                            // SKU ID，可选
	Quantity  int    `json:"quantity" binding:"required,min=1"` // 数量，必填且至少为1
}

// GetCart 获取购物车
// 返回当前用户的所有购物车商品，包含商品详情
//
// HTTP方法: GET
// 路径: /api/v1/cart
// 需要认证: 是
func GetCart(c *gin.Context) {
	// 从上下文获取用户ID
	// 这个值是在AuthMiddleware中设置的
	//
	// Go语法说明：
	// - c.Get() 返回两个值：值和是否存在的布尔值
	// - _ 是空白标识符，用于忽略不需要的返回值
	userID, _ := c.Get("user_id")

	// 查询用户的购物车项
	// Go语法说明：
	// - var 声明变量
	// - []models.CartItem 是CartItem类型的切片（动态数组）
	var cartItems []models.CartItem
	// Where 添加查询条件，Find 执行查询并填充结果
	database.DB.Where("user_id = ?", userID).Find(&cartItems)

	// 定义返回结构体，包含购物车项和商品详情
	// Go语法说明：
	// - 可以在函数内部定义结构体类型
	// - 这种匿名结构体常用于临时数据结构
	type CartItemWithProduct struct {
		models.CartItem                // 嵌入CartItem，继承其所有字段
		Product         models.Product `json:"product"` // 添加商品详情字段
	}

	// 构建返回结果
	var result []CartItemWithProduct
	// 遍历每个购物车项，获取对应的商品信息
	//
	// Go语法说明：
	// - for _, item := range cartItems 是Go的range循环
	// - _ 忽略索引，item 是当前元素的副本
	// - range 可以遍历数组、切片、映射、字符串和通道
	for _, item := range cartItems {
		var product models.Product
		// First 查询单条记录，第二个参数是主键值
		database.DB.First(&product, item.ProductID)

		// 将购物车项和商品信息组合
		// append 向切片追加元素
		result = append(result, CartItemWithProduct{
			CartItem: item,
			Product:  product,
		})
	}

	// 返回JSON响应
	// StatusOK = 200
	c.JSON(http.StatusOK, result)
}

// AddToCart 添加商品到购物车
// 如果商品已在购物车中，则增加数量；否则创建新的购物车项
//
// HTTP方法: POST
// 路径: /api/v1/cart
// 需要认证: 是
// 请求体: AddToCartRequest
func AddToCart(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 解析请求体
	var req AddToCartRequest
	// ShouldBindJSON 将请求体的JSON解析到结构体
	// 同时会根据binding标签进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		// 验证失败，返回400错误
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查商品是否存在
	var product models.Product
	// First 的 Error 字段包含查询错误（如果有）
	if err := database.DB.First(&product, req.ProductID).Error; err != nil {
		// 商品不存在，返回404
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 检查库存是否充足
	if product.Stock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// 检查购物车中是否已存在该商品
	var cartItem models.CartItem
	// 查询条件：用户ID + 商品ID + SKU ID
	err := database.DB.Where("user_id = ? AND product_id = ? AND sku_id = ?",
		userID, req.ProductID, req.SKUID).First(&cartItem).Error

	// Go语法说明：
	// - err == nil 表示查询成功，即购物车中已有该商品
	if err == nil {
		// 商品已存在，更新数量
		cartItem.Quantity += req.Quantity
		// Save 保存更新
		if err := database.DB.Save(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart"})
			return
		}
		c.JSON(http.StatusOK, cartItem)
		return
	}

	// 商品不存在于购物车，创建新的购物车项
	cartItem = models.CartItem{
		// 类型断言：将interface{}转换为uint64
		// Go语法说明：
		// - userID.(uint64) 是类型断言
		// - 将空接口类型转换为具体类型
		// - 如果类型不匹配会panic
		UserID:    userID.(uint64),
		ProductID: req.ProductID,
		SKUID:     req.SKUID,
		Quantity:  req.Quantity,
	}

	// Create 创建新记录
	if err := database.DB.Create(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to cart"})
		return
	}

	// 返回201 Created状态码
	c.JSON(http.StatusCreated, cartItem)
}

// UpdateCartItem 更新购物车项数量
// 修改指定购物车项的商品数量
//
// HTTP方法: PUT
// 路径: /api/v1/cart/:id
// 需要认证: 是
func UpdateCartItem(c *gin.Context) {
	userID, _ := c.Get("user_id")
	// 从URL路径参数获取购物车项ID
	// strconv.ParseUint 将字符串转换为无符号整数
	// 参数：字符串, 进制(10进制), 位数(64位)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询购物车项，确保属于当前用户
	var cartItem models.CartItem
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&cartItem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart item not found"})
		return
	}

	// 定义更新数据结构
	// 使用匿名结构体，只包含需要更新的字段
	var updateData struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查库存
	var product models.Product
	database.DB.First(&product, cartItem.ProductID)
	if product.Stock < updateData.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// 更新数量并保存
	cartItem.Quantity = updateData.Quantity
	if err := database.DB.Save(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
		return
	}

	c.JSON(http.StatusOK, cartItem)
}

// RemoveFromCart 从购物车移除商品
// 删除指定的购物车项
//
// HTTP方法: DELETE
// 路径: /api/v1/cart/:id
// 需要认证: 是
func RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// Delete 删除记录
	// 条件：ID匹配且属于当前用户（安全检查）
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove from cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart"})
}

// ClearCart 清空购物车
// 删除当前用户的所有购物车项
//
// HTTP方法: DELETE
// 路径: /api/v1/cart
// 需要认证: 是
func ClearCart(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 删除该用户的所有购物车项
	if err := database.DB.Where("user_id = ?", userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared"})
}
