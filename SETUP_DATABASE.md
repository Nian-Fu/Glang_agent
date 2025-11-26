# 数据库配置指南

## 问题说明

启动服务时出现数据库连接错误：
```
Error 1045 (28000): Access denied for user 'root'@'localhost' (using password: YES)
```

## 解决方案

### 方法一：配置数据库密码

1. **创建 `.env` 文件**（如果不存在）：
   ```bash
   cp .env.example .env
   ```

2. **编辑 `.env` 文件**，设置正确的数据库密码：
   ```env
   DB_HOST=localhost
   DB_PORT=3306
   DB_USER=root
   DB_PASSWORD=你的MySQL密码  # 修改这里
   DB_NAME=ecommerce_db
   ```

3. **创建数据库**（如果还没有创建）：
   ```bash
   mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS ecommerce_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
   ```

4. **导入数据库结构**：
   ```bash
   mysql -u root -p ecommerce_db < database/schema.sql
   ```

### 方法二：使用无密码的 root 用户（仅开发环境）

如果你的 MySQL root 用户没有密码，编辑 `.env` 文件：
```env
DB_PASSWORD=
```

### 方法三：使用 Docker Compose（推荐）

使用 Docker Compose 会自动配置数据库：

```bash
docker-compose up -d
```

这将启动 MySQL 和所有微服务，数据库密码在 `docker-compose.yml` 中配置为 `password`。

## 验证数据库连接

测试数据库连接：
```bash
mysql -u root -p -e "USE ecommerce_db; SHOW TABLES;"
```

应该能看到以下表：
- users
- user_addresses
- categories
- products
- product_skus
- cart_items
- orders
- order_items
- payments
- coupons
- user_coupons

## 重新启动服务

配置好数据库后，重新启动服务：

```bash
./start.sh
```

或者使用 Docker Compose：

```bash
docker-compose up -d
```

## 常见问题

### 1. 忘记 MySQL root 密码

重置密码：
```bash
# macOS (Homebrew)
brew services stop mysql
mysqld_safe --skip-grant-tables &
mysql -u root
# 在 MySQL 中执行：
# ALTER USER 'root'@'localhost' IDENTIFIED BY '新密码';
# FLUSH PRIVILEGES;
```

### 2. MySQL 服务未启动

启动 MySQL：
```bash
# macOS (Homebrew)
brew services start mysql

# Linux
sudo systemctl start mysql
```

### 3. 端口被占用

检查端口占用：
```bash
lsof -i :3306
```

停止占用端口的进程或修改 MySQL 端口配置。

