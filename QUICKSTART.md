# 快速启动指南

## 前置要求

1. **Go 1.21+** - [下载地址](https://golang.org/dl/)
2. **MySQL 5.7+** - [下载地址](https://dev.mysql.com/downloads/mysql/)
3. **Git** (可选)

## 快速开始

### 1. 克隆项目（如果从 Git 仓库）

```bash
git clone <repository-url>
cd Glang_agent
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置数据库

#### 创建数据库

```bash
mysql -u root -p < database/schema.sql
```

或者手动创建：

```sql
CREATE DATABASE ecommerce_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

然后导入表结构：

```bash
mysql -u root -p ecommerce_db < database/schema.sql
```

#### 配置环境变量

创建 `.env` 文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件，修改数据库连接信息：

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=ecommerce_db
```

### 4. 启动服务

#### 方式一：使用启动脚本（推荐）

```bash
chmod +x start.sh
./start.sh
```

#### 方式二：手动启动各个服务

打开多个终端窗口，分别运行：

**终端 1 - 用户服务**
```bash
go run services/user-service/main.go
```

**终端 2 - 商品服务**
```bash
go run services/product-service/main.go
```

**终端 3 - 购物车服务**
```bash
go run services/cart-service/main.go
```

**终端 4 - 订单服务**
```bash
go run services/order-service/main.go
```

**终端 5 - 支付服务**
```bash
go run services/payment-service/main.go
```

**终端 6 - API 网关**
```bash
go run services/api-gateway/main.go
```

### 5. 访问应用

打开浏览器访问：**http://localhost:8080**

## 使用 Docker 启动（可选）

### 使用 Docker Compose

```bash
docker-compose up -d
```

这将启动所有服务，包括 MySQL 数据库。

访问：**http://localhost:8080**

### 停止服务

```bash
docker-compose down
```

## 测试 API

### 1. 注册用户

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
  }'
```

### 2. 登录

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "123456"
  }'
```

保存返回的 `token`，用于后续请求。

### 3. 获取商品列表

```bash
curl http://localhost:8080/api/v1/products
```

### 4. 添加到购物车（需要 token）

```bash
curl -X POST http://localhost:8080/api/v1/cart \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "product_id": 1,
    "quantity": 2
  }'
```

## 常见问题

### 1. 数据库连接失败

- 检查 MySQL 服务是否运行
- 确认 `.env` 文件中的数据库配置正确
- 确认数据库已创建

### 2. 端口被占用

修改 `.env` 文件中的端口配置，或停止占用端口的进程。

### 3. 依赖下载失败

```bash
go env -w GOPROXY=https://goproxy.cn,direct
go mod download
```

### 4. 前端页面无法访问

- 确认 API 网关服务已启动（端口 8080）
- 检查浏览器控制台是否有错误
- 确认所有微服务都已启动

## 下一步

- 查看 [README.md](README.md) 了解详细文档
- 查看 API 接口文档
- 探索代码结构
- 添加新功能

## 技术支持

如有问题，请提交 Issue 或联系开发团队。

