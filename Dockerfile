# 多阶段构建 Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 复制 go mod 文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建各个服务（需要包含所有相关文件）
RUN cd ./services/user-service && CGO_ENABLED=0 GOOS=linux go build -o ../../user-service .
RUN cd ./services/product-service && CGO_ENABLED=0 GOOS=linux go build -o ../../product-service .
RUN cd ./services/cart-service && CGO_ENABLED=0 GOOS=linux go build -o ../../cart-service .
RUN cd ./services/order-service && CGO_ENABLED=0 GOOS=linux go build -o ../../order-service .
RUN cd ./services/payment-service && CGO_ENABLED=0 GOOS=linux go build -o ../../payment-service .
RUN cd ./services/api-gateway && CGO_ENABLED=0 GOOS=linux go build -o ../../api-gateway .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# 复制可执行文件
COPY --from=builder /app/user-service .
COPY --from=builder /app/product-service .
COPY --from=builder /app/cart-service .
COPY --from=builder /app/order-service .
COPY --from=builder /app/payment-service .
COPY --from=builder /app/api-gateway .

# 复制前端文件
COPY --from=builder /app/web ./web

EXPOSE 8001 8002 8003 8004 8005 8080

# 默认命令（会被 docker-compose 覆盖）
CMD ["./api-gateway"]

