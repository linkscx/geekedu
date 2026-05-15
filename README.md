# GeekEdu 在线知识付费平台

GeekEdu 是一个功能完善的在线知识付费平台，支持课程发布、视频上传、在线支付、AI 智能出题等核心功能。系统采用微服务架构，通过消息队列实现异步处理，提供高性能、高可用的在线教育解决方案。

## 核心功能

- **课程管理**：支持课程创建、编辑、分类管理，支持多种付费模式（月付/年付/永久）
- **视频服务**：集成阿里云 OSS，支持大文件分片上传和视频在线播放
- **用户系统**：完整的用户认证体系，支持管理员和学员两种角色
- **订单支付**：订单管理和支付流程，支持课程购买和有效期管理
- **AI 智能出题**：集成 AI 服务，支持自动生成单选题、多选题、判断题等多种题型
- **消息队列**：基于 RabbitMQ 的事件驱动架构，异步处理邮件通知等非核心业务
- **邮件通知**：用户注册、订单支付、视频上传等关键事件的邮件提醒

## 技术栈

**前端**：React 18 + React Router + Ant Design + Axios

**后端**：Go + Gin + gRPC + Protocol Buffers + GORM + OpenAI SDK

**数据存储**：MySQL 8.0 + RabbitMQ + 阿里云 OSS

**部署**：Docker + Docker Compose + Nginx

## 目录
  - [1. 项目结构](#1-项目结构)
  - [2. 如何启动项目](#2-如何启动项目)
  - [3. 如何重新配置OSS Key，以及其他密码配置](#3-如何重新配置oss-key以及其他密码配置)

## 1. 项目结构

```
geekedu-project/
├── web-server/             # Web 接口服务 (Gin JWT)
│   ├──  routes/            # 路由
│   ├──  middlewares/       # 中间件
│   ├──  controllers/       # 控制器
│   ├──  client/            # gRPC客户端
│   └──  Dockerfile         # web-Server Docker 配置
├── logic-server/           # 业务逻辑服务 (gRPC)
│   ├──  server/            # gRPC服务端
│   ├──  service/           # 业务逻辑服务（邮件服务等）
│   ├──  models/            # 数据库模型
│   ├──  dao/               # 数据访问对象
│   ├──  db/                # 数据库连接
│   ├──  mq/                # RabbitMQ 消息队列
│   │   ├── connection.go   # 连接管理
│   │   ├── producer.go     # 消息发布者
│   │   ├── consumer.go     # 消息消费者
│   │   ├── events/         # 事件定义
│   │   └── handlers/       # 消息处理器
│   └── Dockerfile          # logic-Server Docker 配置
├── common/                 # 公共组件
│   └── logger/             # 日志组件
├── proto/                  # .proto 定义文件
├── frontend/               # 前端代码
│   ├── src/              
│   ├── package.json
│   └── Dockerfile          # 前端 Docker 配置
├── deploy/                 # 部署与运维配置
│   ├── mysql/              # MySQL 配置与初始化
│   │   └── init.sql        # 数据库初始化 SQL 脚本
│   ├── nginx/              # Nginx 配置
│   │   └── nginx.conf      
│   └── docker-compose.yaml # 核心编排文件
├── screenshots/            # 截图文件夹
├── README.md               # 项目说明文档
└── system_design.md        # 系统设计文档
```

## 2. 如何启动项目

- 请确保已安装 Docker 与 Docker Compose。
- 请确保`deploy/.env`文件中的配置正确。
- 本项目使用主机**80、8080、8081、3308、5672、15672**端口，若端口已被占用请修改`deploy/docker-compose.yaml`文件中的端口映射。


1. 进入部署目录`deploy`
```sh
cd deploy
```

2. 一键部署项目
```sh
docker-compose up --build
```

3. 访问项目, 浏览器打开：http://localhost

> docker-compose将启动五个服务:
> - `web-server`：Web 接口服务、gRPC客户端，主机端口 8080, 容器端口 8080
> - `logic-server`：业务逻辑服务、gRPC服务端，主机端口 8081, 容器端口 8080
> - `mysql`：MySQL 数据库服务，主机端口 3308, 容器端口 3306
> - `rabbitmq`：RabbitMQ 消息队列服务，主机端口 5672 (AMQP), 15672 (管理界面)
> - `nginx`：Nginx 反向代理服务，主机端口 80, 容器端口 80



## 3. 如何重新配置OSS Key，以及其他密码配置

1. 进入部署目录`deploy`
```sh
cd deploy
```
2. 复制 `deploy/.env.example` 到 `deploy/.env`
```sh
cp deploy/.env.example deploy/.env
```
3. 填写 `OSS_REGION` 、 `OSS_BUCKET_NAME` 、 `OSS_ACCESS_KEY_ID` 和 `OSS_ACCESS_KEY_SECRET`，例如：
```sh
OSS_REGION=oss-cn-beijing
OSS_BUCKET_NAME=geekedu-bucket
OSS_ACCESS_KEY_ID=your-access-key-id
OSS_ACCESS_KEY_SECRET=your-access-key-secret
```

4. 填写其他密码配置，例如：

- 数据库密码配置（需要保证下面两个密码一致）
```sh
MYSQL_ROOT_PASSWORD=your-root-password
MYSQL_PASSWORD=your-password
```

- JWT配置
```sh
JWT_SECRET_KEY=your-jwt-secret-key
JWT_ISSUER=your-issuer
```

- RabbitMQ配置
```sh
RABBITMQ_URL=amqp://geekedu:geekedu123@rabbitmq:5672/geekedu
RABBITMQ_USER=geekedu
RABBITMQ_PASSWORD=geekedu123
RABBITMQ_VHOST=geekedu
```

- SMTP邮件服务配置（可选，用于发送欢迎邮件、支付确认邮件等）
```sh
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=noreply@geekedu.com
SMTP_PASSWORD=your-smtp-password
SMTP_FROM=GeekEdu <noreply@geekedu.com>
```

## 4. Docker 工作流说明

### 代码修改后的部署流程

- **修改了代码**（Go/React源代码）：需要重新构建镜像
  ```sh
  docker-compose down
  docker-compose up --build
  ```

- **仅修改了配置**（.env文件、nginx.conf等）：只需重启容器
  ```sh
  docker-compose down
  docker-compose up -d
  ```

- **查看服务日志**：
  ```sh
  docker-compose logs -f [service-name]
  # 例如: docker-compose logs -f logic-server
  ```