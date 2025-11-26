# 启动项目指南

## 当前状态

项目已创建完成，但在启动前需要配置数据库。

## 快速启动步骤

### 1. 配置数据库

**重要：** 必须先配置数据库才能启动服务。

#### 选项 A：使用现有 MySQL（需要密码）

1. 创建 `.env` 文件并配置数据库密码：
   ```bash
   # 如果 .env 文件不存在，创建它
   cat > .env << EOF
   DB_HOST=localhost
   DB_PORT=3306
   DB_USER=root
   DB_PASSWORD=你的MySQL密码
   DB_NAME=ecommerce_db
   
   USER_SERVICE_PORT=8001
   PRODUCT_SERVICE_PORT=8002
   CART_SERVICE_PORT=8003
   ORDER_SERVICE_PORT=8004
   PAYMENT_SERVICE_PORT=8005
   API_GATEWAY_PORT=8080
   
   JWT_SECRET=your-secret-key-change-in-production
   JWT_EXPIRE_HOURS=24
   EOF
   ```

2. 创建数据库：
   ```bash
   mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS ecommerce_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
   ```

3. 导入数据库结构：
   ```bash
   mysql -u root -p ecommerce_db < database/schema.sql
   ```

#### 选项 B：使用 Docker Compose（推荐，最简单）

```bash
docker-compose up -d
```

这将自动启动 MySQL 和所有微服务，无需手动配置。

### 2. 启动服务

#### 方式一：使用启动脚本

```bash
./start.sh
```

#### 方式二：使用 Docker Compose

```bash
docker-compose up -d
```

查看日志：
```bash
docker-compose logs -f
```

### 3. 访问应用

打开浏览器访问：**http://localhost:8080**

## 验证服务状态

检查服务是否正常运行：

```bash
# 检查端口占用
lsof -ti:8001,8002,8003,8004,8005,8080

# 测试 API
curl http://localhost:8080/api/v1/products
```

## 停止服务

### 如果使用启动脚本

按 `Ctrl+C` 停止所有服务

### 如果使用 Docker Compose

```bash
docker-compose down
```

## 常见问题

### 1. 数据库连接失败

错误信息：`Access denied for user 'root'@'localhost'`

**解决方案：**
- 检查 `.env` 文件中的 `DB_PASSWORD` 是否正确
- 确认 MySQL 服务正在运行：`brew services list` (macOS) 或 `systemctl status mysql` (Linux)
- 参考 `SETUP_DATABASE.md` 获取详细说明

### 2. 端口被占用

错误信息：`bind: address already in use`

**解决方案：**
```bash
# 查找占用端口的进程
lsof -ti:8080

# 停止进程
kill -9 $(lsof -ti:8080)
```

### 3. 模板文件找不到

**解决方案：**
确保从项目根目录运行 API 网关，或使用 Docker Compose。

### 4. 服务启动后立即退出

**检查：**
1. 数据库连接是否成功
2. 查看服务日志：`./start.sh` 的输出或 `docker-compose logs`

## 下一步

- 查看 [README.md](README.md) 了解项目结构
- 查看 [QUICKSTART.md](QUICKSTART.md) 了解详细使用说明
- 查看 [SETUP_DATABASE.md](SETUP_DATABASE.md) 了解数据库配置

## 测试 API

服务启动后，可以测试以下 API：

```bash
# 获取商品列表
curl http://localhost:8080/api/v1/products

# 注册用户
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","email":"test@example.com","password":"123456"}'

# 登录
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```

保存登录返回的 `token`，用于后续需要认证的请求。

