// Package main 商品服务处理函数
// 本文件包含商品和分类相关的所有HTTP处理函数
// 实现了商品的查询、搜索、分类管理等功能
package main

// 导入所需的包
import (
	"glang_agent/common/database" // 数据库包
	"glang_agent/common/models"   // 模型包
	"net/http"                    // HTTP包
	"strconv"                     // 字符串转换包

	"github.com/gin-gonic/gin" // Gin框架
)

// GetCategories 获取分类列表
// 返回商品分类列表，支持按父分类筛选
//
// HTTP方法: GET
// 路径: /api/v1/categories
// 查询参数:
//   - parent_id: 父分类ID（可选，不传则返回顶级分类）
//
// Go语法说明 - GORM链式调用：
// - GORM支持链式调用，每个方法返回修改后的查询对象
// - Where: 添加WHERE条件
// - Order: 添加ORDER BY
// - Find: 执行查询并填充结果
// - First: 查询第一条记录
// - Count: 统计记录数
// - Limit/Offset: 分页
func GetCategories(c *gin.Context) {
	var categories []models.Category
	// 获取查询参数parent_id
	parentID := c.Query("parent_id")

	// 构建查询，只查询启用状态的分类
	query := database.DB.Where("status = ?", 1)

	// 根据parent_id筛选
	if parentID != "" {
		// 有parent_id参数，查询指定父分类下的子分类
		pid, _ := strconv.ParseUint(parentID, 10, 64)
		query = query.Where("parent_id = ?", pid)
	} else {
		// 没有parent_id参数，查询顶级分类（parent_id = 0）
		query = query.Where("parent_id = ?", 0)
	}

	// 按排序字段升序排列
	query.Order("sort_order ASC").Find(&categories)

	// 返回分类列表
	c.JSON(http.StatusOK, categories)
}

// GetCategory 获取单个分类详情
// 根据ID返回分类的详细信息
//
// HTTP方法: GET
// 路径: /api/v1/categories/:id
func GetCategory(c *gin.Context) {
	// 从URL路径获取分类ID
	// Go语法说明：
	// - c.Param("id") 获取路径参数
	// - strconv.ParseUint 将字符串转换为无符号整数
	// - 参数：字符串, 进制(10), 位数(64)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var category models.Category
	// First 查询单条记录，第二个参数是主键值
	if err := database.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	c.JSON(http.StatusOK, category)
}

// GetProducts 获取商品列表
// 返回商品列表，支持分页、排序和分类筛选
//
// HTTP方法: GET
// 路径: /api/v1/products
// 查询参数:
//   - category_id: 分类ID（可选）
//   - page: 页码，默认1
//   - page_size: 每页数量，默认20
//   - sort: 排序字段，默认created_at
//   - order: 排序方向，默认desc
//
// Go语法说明 - 分页实现：
// - LIMIT: 限制返回的记录数
// - OFFSET: 跳过指定数量的记录
// - 公式：offset = (page - 1) * pageSize
func GetProducts(c *gin.Context) {
	var products []models.Product

	// 构建基础查询，只查询上架商品
	query := database.DB.Where("status = ?", 1)

	// 分类筛选
	if categoryID := c.Query("category_id"); categoryID != "" {
		cid, _ := strconv.ParseUint(categoryID, 10, 64)
		query = query.Where("category_id = ?", cid)
	}

	// 分页参数处理
	// c.DefaultQuery 获取查询参数，如果不存在则使用默认值
	// strconv.Atoi 将字符串转换为int
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	// 计算偏移量
	offset := (page - 1) * pageSize

	// 排序参数处理
	sort := c.DefaultQuery("sort", "created_at") // 排序字段
	order := c.DefaultQuery("order", "desc")     // 排序方向
	// 构建排序语句
	query = query.Order(sort + " " + order)

	// 统计总数（用于分页信息）
	var total int64
	// Model 指定查询的模型，Count 统计记录数
	query.Model(&models.Product{}).Count(&total)

	// 执行分页查询
	// Limit 限制返回数量，Offset 跳过记录数
	query.Limit(pageSize).Offset(offset).Find(&products)

	// 返回商品列表和分页信息
	c.JSON(http.StatusOK, gin.H{
		"products":  products, // 商品列表
		"total":     total,    // 总记录数
		"page":      page,     // 当前页码
		"page_size": pageSize, // 每页数量
	})
}

// GetProduct 获取单个商品详情
// 返回商品的详细信息，包括SKU列表
//
// HTTP方法: GET
// 路径: /api/v1/products/:id
//
// 返回数据包含：
// - product: 商品基本信息
// - skus: 商品的所有SKU列表
func GetProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询商品
	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 查询商品的SKU列表
	// SKU是商品的不同规格，如颜色、尺寸的组合
	var skus []models.ProductSKU
	// 查询条件：商品ID匹配且状态为启用
	database.DB.Where("product_id = ? AND status = ?", id, 1).Find(&skus)

	// 返回商品和SKU信息
	c.JSON(http.StatusOK, gin.H{
		"product": product,
		"skus":    skus,
	})
}

// SearchProducts 搜索商品
// 根据关键词搜索商品名称和描述
//
// HTTP方法: GET
// 路径: /api/v1/products/search
// 查询参数:
//   - keyword: 搜索关键词（必填）
//   - page: 页码，默认1
//   - page_size: 每页数量，默认20
//
// Go语法说明 - SQL LIKE查询：
// - LIKE '%keyword%' 模糊匹配
// - % 是通配符，匹配任意字符
// - 在Go中需要手动拼接 % 符号
func SearchProducts(c *gin.Context) {
	// 获取搜索关键词
	keyword := c.Query("keyword")
	// 验证关键词不为空
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keyword is required"})
		return
	}

	var products []models.Product

	// 构建搜索查询
	// 搜索商品名称或描述中包含关键词的记录
	// Go语法说明：
	// - "%" + keyword + "%" 构建LIKE模式
	// - Or 添加OR条件
	query := database.DB.Where("status = ?", 1).
		Where("name LIKE ?", "%"+keyword+"%").
		Or("description LIKE ?", "%"+keyword+"%")

	// 分页处理
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	// 统计总数
	var total int64
	query.Model(&models.Product{}).Count(&total)

	// 执行查询
	query.Limit(pageSize).Offset(offset).Find(&products)

	// 返回搜索结果
	c.JSON(http.StatusOK, gin.H{
		"products":  products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
