# 第一阶段：构建应用
FROM node:20-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制package.json和package-lock.json
COPY frontend/package*.json ./

# 安装依赖
RUN npm install

# 复制所有文件
COPY frontend/ .

# 构建应用
RUN npm run build

# 第二阶段：使用Nginx托管, 使用轻量级的alpine版本
FROM nginx:alpine

# 安装wget
RUN apk add --no-cache wget

# 将构建产物从builder阶段复制到Nginx目录
COPY --from=builder /app/dist /usr/share/nginx/html

# 复制自定义的Nginx配置
COPY ./deploy/nginx/nginx.conf /etc/nginx/conf.d/default.conf

# 暴露80端口
EXPOSE 80

# 等待web-server就绪再启动Nginx
CMD ["sh", "-c", "while ! wget -q http://web-server:8080/health; do echo 'Waiting for web-server...'; sleep 1; done; nginx -g 'daemon off;'"] 