#!/bin/bash

# 启动所有微服务

echo "Starting all microservices..."

# 启动用户服务
echo "Starting User Service..."
cd services/user-service
go run . &
USER_PID=$!
cd ../..

# 启动商品服务
echo "Starting Product Service..."
cd services/product-service
go run . &
PRODUCT_PID=$!
cd ../..

# 启动购物车服务
echo "Starting Cart Service..."
cd services/cart-service
go run . &
CART_PID=$!
cd ../..

# 启动订单服务
echo "Starting Order Service..."
cd services/order-service
go run . &
ORDER_PID=$!
cd ../..

# 启动支付服务
echo "Starting Payment Service..."
cd services/payment-service
go run . &
PAYMENT_PID=$!
cd ../..

# 等待服务启动
sleep 3

# 启动API网关
echo "Starting API Gateway..."
cd services/api-gateway
go run . &
GATEWAY_PID=$!
cd ../..

echo "All services started!"
echo "User Service PID: $USER_PID"
echo "Product Service PID: $PRODUCT_PID"
echo "Cart Service PID: $CART_PID"
echo "Order Service PID: $ORDER_PID"
echo "Payment Service PID: $PAYMENT_PID"
echo "API Gateway PID: $GATEWAY_PID"
echo ""
echo "Access the application at: http://localhost:8080"
echo ""
echo "Press Ctrl+C to stop all services"

# 等待中断信号
trap "kill $USER_PID $PRODUCT_PID $CART_PID $ORDER_PID $PAYMENT_PID $GATEWAY_PID; exit" INT TERM

wait

