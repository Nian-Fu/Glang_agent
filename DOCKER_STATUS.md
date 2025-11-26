# Docker Compose 项目状态

## ✅ 项目已成功启动！

所有微服务已通过 Docker Compose 成功启动并运行。

## 服务状态

### 运行中的服务

| 服务名称 | 容器名 | 端口 | 状态 |
|---------|--------|------|------|
| MySQL | ecommerce_mysql | 3306 | ✅ Healthy |
| 用户服务 | user_service | 8001 | ✅ Running |
| 商品服务 | product_service | 8002 | ✅ Running |
| 购物车服务 | cart_service | 8003 | ✅ Running |
| 订单服务 | order_service | 8004 | ✅ Running |
| 支付服务 | payment_service | 8005 | ✅ Running |
| API 网关 | api_gateway | 8080 | ✅ Running |

## 访问地址

- **前端界面**: http://localhost:8080
- **API 网关**: http://localhost:8080/api/v1
- **MySQL 数据库**: localhost:3306

## 快速测试

### 1. 测试商品列表 API

```bash
curl http://localhost:8080/api/v1/products
```

### 2. 测试分类 API

```bash
curl http://localhost:8080/api/v1/categories
```

### 3. 注册用户

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
  }'
```

### 4. 用户登录

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "123456"
  }'
```

## 常用命令

### 查看服务状态

```bash
docker-compose ps
```

### 查看服务日志

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f api-gateway
docker-compose logs -f user-service
docker-compose logs -f product-service
```

### 重启服务

```bash
# 重启所有服务
docker-compose restart

# 重启特定服务
docker-compose restart api-gateway
```

### 停止服务

```bash
docker-compose down
```

### 停止并删除数据卷（清理数据）

```bash
docker-compose down -v
```

### 重新构建并启动

```bash
docker-compose up -d --build
```

## 数据库信息

- **数据库名**: ecommerce_db
- **用户名**: root
- **密码**: 123456
- **主机**: localhost (外部) 或 mysql (容器内)

### 连接数据库

```bash
# 从宿主机连接
mysql -h localhost -P 3306 -u root -p123456 ecommerce_db

# 从容器内连接
docker-compose exec mysql mysql -uroot -p123456 ecommerce_db
```

## 项目结构

```
Glang_agent/
├── services/          # 微服务
│   ├── user-service/      # 用户服务
│   ├── product-service/   # 商品服务
│   ├── cart-service/      # 购物车服务
│   ├── order-service/     # 订单服务
│   ├── payment-service/   # 支付服务
│   └── api-gateway/       # API 网关
├── common/            # 公共模块
├── database/          # 数据库脚本
├── web/               # 前端文件
├── docker-compose.yml # Docker Compose 配置
└── Dockerfile         # Docker 镜像构建文件
```

## 下一步

1. 打开浏览器访问 http://localhost:8080 查看前端界面
2. 测试注册和登录功能
3. 浏览商品并添加到购物车
4. 创建订单并测试支付流程

## 故障排查

### 服务无法启动

1. 检查端口是否被占用：
   ```bash
   lsof -i :8080
   ```

2. 查看服务日志：
   ```bash
   docker-compose logs service-name
   ```

3. 检查数据库连接：
   ```bash
   docker-compose exec mysql mysql -uroot -p123456 -e "SELECT 1;"
   ```

### API 返回 502 错误

- 检查后端服务是否正常运行
- 查看 API 网关日志：`docker-compose logs api-gateway`

### 数据库连接失败

- 确认 MySQL 容器健康状态：`docker-compose ps mysql`
- 检查环境变量配置是否正确

## 注意事项

1. 首次启动时，MySQL 会自动执行 `database/schema.sql` 初始化数据库
2. 所有服务都配置了健康检查，确保依赖服务就绪后才启动
3. 数据持久化存储在 Docker volume `mysql_data` 中
4. 生产环境请修改默认密码和 JWT 密钥

## 技术支持

如有问题，请查看：
- `README.md` - 项目文档
- `QUICKSTART.md` - 快速启动指南
- `SETUP_DATABASE.md` - 数据库配置说明

