# 第一阶段：构建Go应用
FROM golang:1.25-alpine AS builder

# 设置Go环境变量
ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOPROXY=https://goproxy.cn,direct

# 设置工作目录
WORKDIR /app

# 创建必要的目录
RUN mkdir -p logic-server common proto

# 设置工作目录
WORKDIR /app/proto

# 复制proto的go mod和go sum文件
COPY proto/go.mod proto/go.sum ./

# 下载依赖
RUN go mod download

# 设置工作目录
WORKDIR /app/common

# 复制common的go mod和go sum文件
COPY common/go.mod common/go.sum ./

# 下载common的依赖
RUN go mod download

# 设置工作目录
WORKDIR /app/logic-server

# 复制logic-server的go mod和go sum文件
COPY logic-server/go.mod logic-server/go.sum ./

# 下载依赖
RUN go mod download

# 设置工作目录
WORKDIR /app

# 复制源代码
COPY logic-server/ ./logic-server/
COPY common/ ./common/
COPY proto/ ./proto/

# 设置工作目录
WORKDIR /app/logic-server

# 构建应用
RUN go build -o main .

# 第二阶段：运行阶段，alpine是轻量级的linux发行版，适合部署在docker中
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 从builder阶段复制二进制文件
COPY --from=builder /app/logic-server/main .

# 复制环境配置文件，也可以不需要，视具体情况
# COPY --from=builder /app/.env .

# 暴露80端口
EXPOSE 80

# 等待mysql启动
CMD ["sh", "-c", "while ! nc -z mysql 3306; do echo 'Waiting for MySQL...'; sleep 1; done; ./main"] 