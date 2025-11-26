package main

import (
	"glang_agent/common/database"
	"glang_agent/common/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AddToCartRequest struct {
	ProductID uint64 `json:"product_id" binding:"required"`
	SKUID     uint64 `json:"sku_id"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

// GetCart 获取购物车
func GetCart(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var cartItems []models.CartItem
	database.DB.Where("user_id = ?", userID).Find(&cartItems)

	// 获取商品详情
	type CartItemWithProduct struct {
		models.CartItem
		Product models.Product `json:"product"`
	}

	var result []CartItemWithProduct
	for _, item := range cartItems {
		var product models.Product
		database.DB.First(&product, item.ProductID)

		result = append(result, CartItemWithProduct{
			CartItem: item,
			Product:  product,
		})
	}

	c.JSON(http.StatusOK, result)
}

// AddToCart 添加到购物车
func AddToCart(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查商品是否存在
	var product models.Product
	if err := database.DB.First(&product, req.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 检查库存
	if product.Stock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// 检查购物车中是否已存在
	var cartItem models.CartItem
	err := database.DB.Where("user_id = ? AND product_id = ? AND sku_id = ?",
		userID, req.ProductID, req.SKUID).First(&cartItem).Error

	if err == nil {
		// 更新数量
		cartItem.Quantity += req.Quantity
		if err := database.DB.Save(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart"})
			return
		}
		c.JSON(http.StatusOK, cartItem)
		return
	}

	// 创建新的购物车项
	cartItem = models.CartItem{
		UserID:    userID.(uint64),
		ProductID: req.ProductID,
		SKUID:     req.SKUID,
		Quantity:  req.Quantity,
	}

	if err := database.DB.Create(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to cart"})
		return
	}

	c.JSON(http.StatusCreated, cartItem)
}

// UpdateCartItem 更新购物车项
func UpdateCartItem(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var cartItem models.CartItem
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&cartItem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart item not found"})
		return
	}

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

	cartItem.Quantity = updateData.Quantity
	if err := database.DB.Save(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
		return
	}

	c.JSON(http.StatusOK, cartItem)
}

// RemoveFromCart 从购物车移除
func RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove from cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart"})
}

// ClearCart 清空购物车
func ClearCart(c *gin.Context) {
	userID, _ := c.Get("user_id")

	if err := database.DB.Where("user_id = ?", userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared"})
}
