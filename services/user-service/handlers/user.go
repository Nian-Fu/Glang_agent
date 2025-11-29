// Package handlers 用户服务处理函数包
// 本文件包含用户相关的所有HTTP处理函数
// 实现了用户注册、登录、资料管理、地址管理等功能
package handlers

// 导入所需的包
import (
	"glang_agent/common/database" // 数据库包，提供数据库连接
	"glang_agent/common/models"   // 模型包，定义数据结构
	"glang_agent/common/utils"    // 工具包，提供密码哈希和JWT功能
	"net/http"                    // HTTP包，提供状态码常量
	"strconv"                     // 字符串转换包

	"github.com/gin-gonic/gin" // Gin Web框架
)

// RegisterRequest 用户注册请求结构体
// 定义了注册时客户端需要提供的数据
//
// Go语法说明 - 验证标签：
// - binding:"required" 表示字段必填
// - binding:"required,email" 表示必填且必须是有效的邮箱格式
// - binding:"required,min=6" 表示必填且最小长度为6
// - Gin框架会自动根据这些标签进行验证
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`       // 用户名，必填
	Email    string `json:"email" binding:"required,email"`    // 邮箱，必填且格式验证
	Password string `json:"password" binding:"required,min=6"` // 密码，必填且至少6位
	Phone    string `json:"phone"`                             // 手机号，可选
}

// LoginRequest 用户登录请求结构体
// 定义了登录时客户端需要提供的数据
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"` // 邮箱，必填
	Password string `json:"password" binding:"required"`    // 密码，必填
}

// Register 用户注册处理函数
// 创建新用户账号，返回JWT令牌
//
// HTTP方法: POST
// 路径: /api/v1/register
// 需要认证: 否
//
// 请求体示例:
//
//	{
//	    "username": "testuser",
//	    "email": "test@example.com",
//	    "password": "123456",
//	    "phone": "13800138000"
//	}
//
// 业务流程：
// 1. 解析并验证请求数据
// 2. 检查用户名和邮箱是否已存在
// 3. 对密码进行哈希处理
// 4. 创建用户记录
// 5. 生成JWT令牌
// 6. 返回用户信息和令牌
func Register(c *gin.Context) {
	// 解析请求体
	var req RegisterRequest
	// ShouldBindJSON 将JSON请求体解析到结构体
	// 同时根据binding标签进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		// 验证失败，返回400错误
		// gin.H 是 map[string]interface{} 的简写
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查用户是否已存在
	// 通过邮箱或用户名查询
	var existingUser models.User
	// Where 添加查询条件，First 获取第一条匹配记录
	// 如果找到记录，err为nil
	if err := database.DB.Where("email = ? OR username = ?", req.Email, req.Username).First(&existingUser).Error; err == nil {
		// 用户已存在，返回409冲突错误
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}

	// 对密码进行哈希处理
	// 永远不要明文存储密码！
	// bcrypt算法会自动生成盐值，每次哈希结果都不同
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// 创建用户对象
	user := models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword, // 存储哈希后的密码
		Phone:        req.Phone,
		Status:       1, // 1表示正常状态
	}

	// 保存到数据库
	// Create 方法会自动填充ID和时间戳字段
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// 生成JWT令牌
	// 令牌包含用户ID和用户名，用于后续的身份验证
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// 返回成功响应
	// StatusCreated = 201，表示资源创建成功
	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"token":   token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// Login 用户登录处理函数
// 验证用户凭据，返回JWT令牌
//
// HTTP方法: POST
// 路径: /api/v1/login
// 需要认证: 否
//
// 请求体示例:
//
//	{
//	    "email": "test@example.com",
//	    "password": "123456"
//	}
//
// 业务流程：
// 1. 解析并验证请求数据
// 2. 根据邮箱查找用户
// 3. 检查用户状态
// 4. 验证密码
// 5. 生成JWT令牌
// 6. 返回用户信息和令牌
func Login(c *gin.Context) {
	// 解析请求体
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 根据邮箱查找用户
	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		// 用户不存在，返回401未授权
		// 注意：为了安全，不要明确告知是用户不存在还是密码错误
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// 检查用户状态
	// Status != 1 表示账号被禁用
	if user.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "User account is disabled"})
		return
	}

	// 验证密码
	// CheckPasswordHash 比较输入密码和存储的哈希值
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// GetProfile 获取用户资料
// 返回当前登录用户的详细信息
//
// HTTP方法: GET
// 路径: /api/v1/profile
// 需要认证: 是
//
// 返回数据包含用户的基本信息，不包含敏感信息（如密码哈希）
func GetProfile(c *gin.Context) {
	// 从上下文获取用户ID
	// 这个值是在AuthMiddleware中设置的
	userID, _ := c.Get("user_id")

	// 查询用户信息
	var user models.User
	// First 的第二个参数是主键值
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 返回用户信息
	// 注意：不返回密码哈希等敏感信息
	c.JSON(http.StatusOK, gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"phone":      user.Phone,
		"real_name":  user.RealName,
		"avatar_url": user.AvatarURL,
		"created_at": user.CreatedAt,
	})
}

// UpdateProfile 更新用户资料
// 更新当前登录用户的个人信息
//
// HTTP方法: PUT
// 路径: /api/v1/profile
// 需要认证: 是
//
// 请求体示例:
//
//	{
//	    "phone": "13800138000",
//	    "real_name": "张三",
//	    "avatar_url": "https://example.com/avatar.jpg"
//	}
//
// 注意：只更新请求中提供的非空字段
func UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 查询当前用户
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 定义更新数据结构
	// 使用匿名结构体，只包含允许更新的字段
	var updateData struct {
		Phone     string `json:"phone"`
		RealName  string `json:"real_name"`
		AvatarURL string `json:"avatar_url"`
	}

	// 解析请求体
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 只更新非空字段
	// Go语法说明：
	// - 空字符串 "" 在条件判断中等同于 false
	// - 这种模式允许部分更新，只修改提供的字段
	if updateData.Phone != "" {
		user.Phone = updateData.Phone
	}
	if updateData.RealName != "" {
		user.RealName = updateData.RealName
	}
	if updateData.AvatarURL != "" {
		user.AvatarURL = updateData.AvatarURL
	}

	// 保存更新
	// Save 方法会更新所有字段
	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

// GetAddresses 获取用户地址列表
// 返回当前用户的所有收货地址
//
// HTTP方法: GET
// 路径: /api/v1/addresses
// 需要认证: 是
func GetAddresses(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 查询该用户的所有地址
	var addresses []models.UserAddress
	// Find 查询多条记录
	database.DB.Where("user_id = ?", userID).Find(&addresses)

	c.JSON(http.StatusOK, addresses)
}

// CreateAddress 创建收货地址
// 为当前用户添加新的收货地址
//
// HTTP方法: POST
// 路径: /api/v1/addresses
// 需要认证: 是
//
// 请求体示例:
//
//	{
//	    "receiver_name": "张三",
//	    "receiver_phone": "13800138000",
//	    "province": "广东省",
//	    "city": "深圳市",
//	    "district": "南山区",
//	    "detail_address": "科技园路1号",
//	    "is_default": 1
//	}
//
// 业务规则：
// - 如果设置为默认地址，会取消其他地址的默认状态
func CreateAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 解析请求体到地址模型
	var address models.UserAddress
	if err := c.ShouldBindJSON(&address); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置用户ID
	// Go语法说明 - 类型断言：
	// - userID.(uint64) 将interface{}类型转换为uint64
	// - 如果类型不匹配会panic
	// - 安全的写法是 value, ok := userID.(uint64)
	address.UserID = userID.(uint64)

	// 如果设置为默认地址，取消其他默认地址
	if address.IsDefault == 1 {
		// Update 更新指定字段
		// Model 指定要更新的模型
		database.DB.Model(&models.UserAddress{}).Where("user_id = ?", userID).Update("is_default", 0)
	}

	// 创建地址记录
	if err := database.DB.Create(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create address"})
		return
	}

	c.JSON(http.StatusCreated, address)
}

// UpdateAddress 更新收货地址
// 修改指定的收货地址信息
//
// HTTP方法: PUT
// 路径: /api/v1/addresses/:id
// 需要认证: 是
//
// 业务规则：
// - 只能更新属于当前用户的地址
// - 如果设置为默认地址，会取消其他地址的默认状态
func UpdateAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	// 从URL路径获取地址ID
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 查询地址，确保属于当前用户
	var address models.UserAddress
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
		return
	}

	// 解析更新数据
	// 注意：这里直接绑定到已存在的address对象
	// 这样可以保留原有的ID和UserID
	if err := c.ShouldBindJSON(&address); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果设置为默认地址，取消其他默认地址
	if address.IsDefault == 1 {
		// 更新其他地址的默认状态，排除当前地址
		database.DB.Model(&models.UserAddress{}).Where("user_id = ? AND id != ?", userID, id).Update("is_default", 0)
	}

	// 保存更新
	if err := database.DB.Save(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update address"})
		return
	}

	c.JSON(http.StatusOK, address)
}

// DeleteAddress 删除收货地址
// 删除指定的收货地址
//
// HTTP方法: DELETE
// 路径: /api/v1/addresses/:id
// 需要认证: 是
//
// 业务规则：
// - 只能删除属于当前用户的地址
func DeleteAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 删除地址
	// 条件：ID匹配且属于当前用户（安全检查）
	// Delete 方法执行软删除或硬删除（取决于模型配置）
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.UserAddress{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete address"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Address deleted successfully"})
}
