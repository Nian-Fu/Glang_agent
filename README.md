# 微服务电商平台

基于 Golang 开发的微服务架构电商平台，包含用户服务、商品服务、购物车服务、订单服务和支付服务。

## 技术栈

- **后端框架**: Gin
- **数据库**: MySQL
- **ORM**: GORM
- **认证**: JWT
- **前端**: Vue.js 3 + HTML/CSS

## 项目结构

```
Glang_agent/
├── common/                 # 公共模块
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── models/            # 数据模型
│   ├── middleware/        # 中间件
│   └── utils/             # 工具函数
├── services/              # 微服务
│   ├── user-service/      # 用户服务 (端口: 8001)
│   ├── product-service/   # 商品服务 (端口: 8002)
│   ├── cart-service/      # 购物车服务 (端口: 8003)
│   ├── order-service/     # 订单服务 (端口: 8004)
│   ├── payment-service/   # 支付服务 (端口: 8005)
│   └── api-gateway/       # API网关 (端口: 8080)
├── database/              # 数据库脚本
│   └── schema.sql         # 数据库结构
├── web/                   # 前端文件
│   ├── templates/         # HTML模板
│   └── static/            # 静态资源
│       ├── css/           # 样式文件
│       └── js/            # JavaScript文件
└── go.mod                 # Go模块文件
```

## 数据库设计

### 核心表结构

1. **users** - 用户表
2. **user_addresses** - 用户地址表
3. **categories** - 商品分类表
4. **products** - 商品表
5. **product_skus** - 商品SKU表
6. **cart_items** - 购物车表
7. **orders** - 订单表
8. **order_items** - 订单项表
9. **payments** - 支付记录表
10. **coupons** - 优惠券表
11. **user_coupons** - 用户优惠券表

详细数据库设计请查看 `database/schema.sql`

## 安装和运行

### 1. 环境要求

- Go 1.21+
- MySQL 5.7+
- Node.js (可选，用于前端开发)

### 2. 数据库设置

```bash
# 创建数据库
mysql -u root -p < database/schema.sql
```

### 3. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件，设置数据库连接信息等。

### 4. 安装依赖

```bash
go mod download
```

### 5. 运行服务

#### 方式一：分别启动各个服务

```bash
# 终端1 - 用户服务
go run services/user-service/main.go

# 终端2 - 商品服务
go run services/product-service/main.go

# 终端3 - 购物车服务
go run services/cart-service/main.go

# 终端4 - 订单服务
go run services/order-service/main.go

# 终端5 - 支付服务
go run services/payment-service/main.go

# 终端6 - API网关
go run services/api-gateway/main.go
```

#### 方式二：使用启动脚本

```bash
chmod +x start.sh
./start.sh
```

### 6. 访问应用

- 前端界面: http://localhost:8080
- API网关: http://localhost:8080/api/v1

## API 接口文档

### 用户服务

- `POST /api/v1/register` - 用户注册
- `POST /api/v1/login` - 用户登录
- `GET /api/v1/profile` - 获取用户信息（需认证）
- `PUT /api/v1/profile` - 更新用户信息（需认证）
- `GET /api/v1/addresses` - 获取地址列表（需认证）
- `POST /api/v1/addresses` - 创建地址（需认证）

### 商品服务

- `GET /api/v1/categories` - 获取分类列表
- `GET /api/v1/products` - 获取商品列表
- `GET /api/v1/products/:id` - 获取商品详情
- `GET /api/v1/products/search` - 搜索商品

### 购物车服务

- `GET /api/v1/cart` - 获取购物车（需认证）
- `POST /api/v1/cart` - 添加到购物车（需认证）
- `PUT /api/v1/cart/:id` - 更新购物车项（需认证）
- `DELETE /api/v1/cart/:id` - 删除购物车项（需认证）

### 订单服务

- `POST /api/v1/orders` - 创建订单（需认证）
- `GET /api/v1/orders` - 获取订单列表（需认证）
- `GET /api/v1/orders/:id` - 获取订单详情（需认证）
- `PUT /api/v1/orders/:id/cancel` - 取消订单（需认证）

### 支付服务

- `POST /api/v1/payments` - 创建支付（需认证）
- `GET /api/v1/payments/:id` - 获取支付信息（需认证）
- `POST /api/v1/payments/:id/confirm` - 确认支付（需认证）

## 功能特性

### 已实现功能

- ✅ 用户注册/登录/认证
- ✅ 商品浏览和搜索
- ✅ 购物车管理
- ✅ 订单创建和管理
- ✅ 支付处理（模拟）
- ✅ 用户地址管理
- ✅ 微服务架构
- ✅ API网关
- ✅ JWT认证
- ✅ 前端界面

### 待完善功能

- ⏳ 商品SKU管理
- ⏳ 优惠券系统
- ⏳ 订单状态流转
- ⏳ 库存管理优化
- ⏳ 支付集成（支付宝/微信）
- ⏳ 服务发现和配置中心
- ⏳ 日志和监控
- ⏳ 单元测试和集成测试

## 开发说明

### 添加新服务

1. 在 `services/` 目录下创建新服务目录
2. 实现服务的主程序和处理器
3. 在 API 网关中添加路由代理
4. 更新配置文件

### 数据库迁移

使用 GORM 的 AutoMigrate 功能自动迁移数据库表结构。

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

