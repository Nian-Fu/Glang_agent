package main

import (
	"glang_agent/common/database"
	"glang_agent/common/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetCategories 获取分类列表
func GetCategories(c *gin.Context) {
	var categories []models.Category
	parentID := c.Query("parent_id")

	query := database.DB.Where("status = ?", 1)
	if parentID != "" {
		pid, _ := strconv.ParseUint(parentID, 10, 64)
		query = query.Where("parent_id = ?", pid)
	} else {
		query = query.Where("parent_id = ?", 0)
	}

	query.Order("sort_order ASC").Find(&categories)
	c.JSON(http.StatusOK, categories)
}

// GetCategory 获取单个分类
func GetCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var category models.Category
	if err := database.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	c.JSON(http.StatusOK, category)
}

// GetProducts 获取商品列表
func GetProducts(c *gin.Context) {
	var products []models.Product

	query := database.DB.Where("status = ?", 1)

	// 分类筛选
	if categoryID := c.Query("category_id"); categoryID != "" {
		cid, _ := strconv.ParseUint(categoryID, 10, 64)
		query = query.Where("category_id = ?", cid)
	}

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	// 排序
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	query = query.Order(sort + " " + order)

	var total int64
	query.Model(&models.Product{}).Count(&total)
	query.Limit(pageSize).Offset(offset).Find(&products)

	c.JSON(http.StatusOK, gin.H{
		"products":  products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetProduct 获取单个商品
func GetProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 获取SKU
	var skus []models.ProductSKU
	database.DB.Where("product_id = ? AND status = ?", id, 1).Find(&skus)

	c.JSON(http.StatusOK, gin.H{
		"product": product,
		"skus":    skus,
	})
}

// SearchProducts 搜索商品
func SearchProducts(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keyword is required"})
		return
	}

	var products []models.Product
	query := database.DB.Where("status = ?", 1).
		Where("name LIKE ?", "%"+keyword+"%").
		Or("description LIKE ?", "%"+keyword+"%")

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	var total int64
	query.Model(&models.Product{}).Count(&total)
	query.Limit(pageSize).Offset(offset).Find(&products)

	c.JSON(http.StatusOK, gin.H{
		"products":  products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
