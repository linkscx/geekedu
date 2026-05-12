# GeekEdu 系统设计文档

## 目录
- [1. 系统架构图 (生产环境：Docker容器)](#系统架构图-生产环境docker容器)
- [2. 消息队列架构](#消息队列架构)
- [3. API 接口设计](#api-接口设计)
- [4. 数据库设计](#数据库设计)
- [5. OSS配置截图](#oss配置截图)
- [6. 更新日志](#更新日志)

## 系统架构图 (生产环境：Docker容器)
```mermaid
graph TD
    User[👤 用户浏览器]
    
    subgraph Docker Host [宿主机/生产环境]
        P8080[
            端口 8080
            Web-server
        ]
        P8081[
            端口 8081
            Logic-server
        ]
        P3308[
            端口 3308
            MySQL
        ]
        P5672[
            端口 5672
            RabbitMQ AMQP
        ]
        P15672[
            端口 15672
            RabbitMQ 管理界面
        ]
        P80[
            端口 80
            Nginx
        ]
    end

    OSS[☁️OSS对象存储]
    
    subgraph Docker Network [Docker 内部网络]
        subgraph FrontendContainer ["前端容器 (Nginx)"]
            Nginx[Nginx 服务器]
            StaticFiles[静态资源 HTML/JS/CSS]
        end
        
        subgraph WebServerContainer ["Web-Server容器 (Go API)"]
            GinServer[Gin Web Server]
            Controllers[API控制器层]
            GRPCClient[gRPC客户端]
        end
        
        subgraph LogicServerContainer ["Logic-Server容器 (Go gRPC)"]
            GRPCServer[gRPC服务器]
            subgraph LogicService ["业务服务层"]
                Services[数据库服务]
                OSSService[OSS服务]
                EmailService[邮件服务]
            end
            DAO[数据访问层]
            MQProducer[消息发布者]
            MQConsumer[消息消费者]
        end

        subgraph DBContainer ["数据库容器 (MySQL)"]
            MySQL[(MySQL 数据库)]
        end
        
        subgraph MQContainer ["消息队列容器 (RabbitMQ)"]
            RabbitMQ[RabbitMQ 消息队列]
            Queues[队列: order.paid<br/>user.registered<br/>video.uploaded]
        end
    end
    
    %% 流程连线
    User -- "1. 访问 http://localhost" --> P80
    P80 -- "端口映射" --> Nginx
    
    Nginx -- "2. 路径 / (非API请求)" --> StaticFiles
    StaticFiles -.-> |"返回页面/JS/CSS"| User
    
    User -- "3. 发起API请求 /api/..." --> P80
    
    Nginx -- "4. 转发API请求(proxy_pass)" --> GinServer
    GinServer --> Controllers
    Controllers --> GRPCClient
    
    GRPCClient -- "5. gRPC调用业务逻辑" --> GRPCServer
    GRPCServer -- "6. 读写数据库请求" --> Services
    GRPCServer -- "9. 读写文件请求"--> OSSService
    Services --> DAO

    DAO -- "7. 读写数据" --> MySQL
    MySQL -.-> |"返回数据"| DAO
    DAO -.-> |"返回数据"| Services
    
    Services -- "8. 返回数据" --> GRPCServer
    OSSService -- "10. 返回预签名URL" --> GRPCServer
    GRPCServer -.-> |"gRPC响应"| GRPCClient
    
    User -- "11. 直连上传/下载文件" --> OSS
    OSS -.-> |"上传成功通知"| User
    
    GRPCClient -.-> |"返回处理结果"| Controllers
    Controllers -.-> |"返回JSON"| GinServer
    GinServer -.-> |"API响应"| Nginx
    Nginx -.-> |"响应客户端"| User
    
    %% 消息队列流程
    Services -- "12. 发布事件" --> MQProducer
    MQProducer -- "13. 推送消息" --> RabbitMQ
    RabbitMQ --> Queues
    Queues -- "14. 消费消息" --> MQConsumer
    MQConsumer -- "15. 处理事件" --> EmailService
    EmailService -.-> |"16. 发送邮件"| User
    
    %% 样式
    style User fill:#f9f,stroke:#333,stroke-width:2px
    style Nginx fill:#bbf,stroke:#333,stroke-width:2px
    style GinServer fill:#bfb,stroke:#333,stroke-width:2px
    style GRPCServer fill:#fbb,stroke:#333,stroke-width:2px
    style MySQL fill:#ff9,stroke:#333,stroke-width:2px
    style Services fill:#ffb,stroke:#333,stroke-width:2px
    style OSSService fill:#ffb,stroke:#333,stroke-width:2px
    style EmailService fill:#ffb,stroke:#333,stroke-width:2px
    style OSS fill:#bef,stroke:#333,stroke-width:2px
    style RabbitMQ fill:#faa,stroke:#333,stroke-width:2px
    style MQProducer fill:#afa,stroke:#333,stroke-width:2px
    style MQConsumer fill:#afa,stroke:#333,stroke-width:2px
```

## 消息队列架构

### 概述

GeekEdu 采用 RabbitMQ 实现事件驱动架构，将非核心业务逻辑异步化处理，提升系统性能和可用性。

### 消息队列拓扑

**Exchange**: `geekedu.events` (Topic 类型)

**队列和路由**：

| 队列名称 | Routing Key | 用途 | 消费者 |
|---------|-------------|------|--------|
| `geekedu.order.paid` | `order.paid` | 订单支付成功事件 | OrderHandler |
| `geekedu.user.registered` | `user.registered` | 用户注册事件 | UserHandler |
| `geekedu.video.uploaded` | `video.uploaded` | 视频上传完成事件 | VideoHandler |

**死信队列**：每个队列自动配置对应的 `.dlq` 死信队列，用于处理失败消息

### 事件流程

#### 订单支付流程

```
用户支付请求
  ↓
PayOrder (同步)
  ├─ 更新订单状态为已支付
  ├─ 更新课程有效期（立即授权）
  ├─ 发布 order.paid 事件 (异步)
  └─ 返回成功响应
  
order.paid 事件消费者 (异步)
  ├─ 发送支付确认邮件
  ├─ 发送课程访问指南邮件
  └─ 记录分析数据
```

**关键设计**：课程访问授权保持同步，确保用户支付后立即可以访问课程

#### 用户注册流程

```
用户注册请求
  ↓
CreateUser (同步)
  ├─ 密码哈希
  ├─ 创建用户记录
  ├─ 发布 user.registered 事件 (异步)
  └─ 返回成功响应
  
user.registered 事件消费者 (异步)
  ├─ 发送欢迎邮件
  └─ 初始化用户配置
```

#### 视频上传流程

```
视频分片上传完成
  ↓
CompleteMultipartUpload (同步)
  ├─ 合并分片
  ├─ 发布 video.uploaded 事件 (异步)
  └─ 返回成功响应
  
video.uploaded 事件消费者 (异步)
  ├─ 更新数据库视频信息
  └─ 通知课程创建者
```

### 错误处理策略

1. **消息持久化**：所有消息和队列都设置为 durable
2. **手动确认**：消费者手动 ACK，确保消息处理成功后才删除
3. **重试机制**：失败消息自动重新入队，最多重试 5 次
4. **死信队列**：超过重试次数的消息进入死信队列，便于人工排查
5. **超时控制**：每条消息处理超时时间 30 秒

### 邮件服务

系统集成 SMTP 邮件服务，支持以下场景：

- **用户注册成功**：发送欢迎邮件，包含平台介绍和快速入门指南
- **订单支付成功**：发送支付确认邮件和课程访问指南
- **视频上传完成**：通知课程创建者视频已成功处理

**配置要求**：
- SMTP 服务器地址和端口（支持 TLS 加密）
- SMTP 认证用户名和密码
- 发件人邮箱地址

**邮件模板**：使用 HTML 格式，包含课程信息、订单详情等动态内容



## API 接口设计

### 目录

- [概述](#概述)
- [认证机制](#认证机制)
- [响应格式](#响应格式)
- [API接口](#api接口)
  - [认证接口](#认证接口)
  - [用户管理](#用户管理)
  - [课程管理](#课程管理)
  - [分类管理](#分类管理)
  - [订单管理](#订单管理)
  - [题目管理](#题目管理)

### 概述

本章节详细描述了GeekEdu在线知识付费平台后端API接口，包括认证、用户管理、课程管理、分类管理和订单管理等功能。

### 认证机制

系统使用JWT（JSON Web Token）进行认证。除登录、注册、课程列表相关的接口外，所有接口都需要在Cookie中携带token。

#### 认证流程

1. 调用登录接口获取token
2. 在后续请求的Cookie中添加：`token={token}`

#### 权限级别

系统有三种角色：
- **管理员(role=1)**: 可以创建、编辑管理自己的课程，也可以浏览、购买和观看其他管理员创建的课程。
- **普通学员(role=2)**: 可以浏览课程、购买课程和观看视频

### 响应格式

所有API返回统一的JSON格式：

```json
{
  "code": 0,         // 状态码，0表示成功，小于0表示错误
  "msg": "成功",      // 响应消息
  "data": {}         // 响应数据，可能是对象、数组或null
}
```

常见状态码：
- 0: 请求成功
- -1: 请求参数错误
- -2: 未授权（未登录或token无效）
- -3: 权限不足
- -4: 资源不存在
- -5: 服务器内部错误

### API接口

#### 认证接口

##### 登录

- **URL**: `/api/v1/auth/login`
- **方法**: POST
- **权限**: 无需认证
- **请求参数**:

  ```json
  {
    "username_or_email": "admin@example.com",
    "password": "password123"
  }
  ```
- **参数解释**:
  - `username_or_email`: 可以使用用户名或邮箱登录
  - `password`: 密码

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "登录成功",
    "data": {
      "token_type": "Bearer",
      "Expiry_in": 86400
    }
  }
  ```
- **响应解释**:
    - `token_type`: 固定为"Bearer"
    - `Expiry_in`: token过期时间，单位秒(默认24小时)

##### 注册

- **URL**: `/api/v1/auth/register`
- **方法**: POST
- **权限**: 无需认证
- **请求参数**:

  ```json
  {
    "email": "user@example.com",
    "password": "password123",
    "username": "新用户",
    "role": 2
  }
  ```
- **参数解释**:
    - `email`: 用户邮箱，用于登录和注册
    - `password`: 用户密码，用于登录和注册
    - `username`: 用户名，用于显示和识别用户
    - `role`: 用户角色，1为管理员，2为普通学员

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "用户创建成功",
    "data": {
      "id": 1,
      "email": "user@example.com",
      "username": "新用户",
      "role": 2,
      "status": 1,
      "last_login_time": "2023-05-10T15:30:45Z",
      "created_at": "2023-05-01T10:00:00Z",
      "updated_at": "2023-05-10T15:30:45Z"
    }
  }
  ```
- **响应解释**:
    - `id`: 用户ID，系统自动分配
    - `email`: 用户邮箱，用于登录和注册
    - `username`: 用户名，用于显示和识别用户
    - `role`: 用户角色，1为管理员，2为普通学员
    - `status`: 用户状态，1为正常，0为禁用
    - `last_login_time`: 上次登录时间
    - `created_at`: 创建时间
    - `updated_at`: 更新时间

##### 登出

- **URL**: `/api/v1/auth/logout`
- **方法**: POST
- **权限**: 无需认证
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": null
  }
  ```

#### 用户管理

##### 获取当前用户信息

- **URL**: `/api/v1/user/profile`
- **方法**: GET
- **权限**: 需认证（所有用户）
- **请求参数**: 无
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": {
      "id": 1,
      "email": "admin@example.com",
      "username": "管理员",
      "role": 1,
      "status": 1,
      "last_login_time": "2023-05-10T15:30:45Z",
      "created_at": "2023-05-01T10:00:00Z",
      "updated_at": "2023-05-10T15:30:45Z"
    }
  }
  ```
- **响应解释**:
    - `id`: 用户ID，系统自动分配
    - `email`: 用户邮箱，用于登录和注册
    - `username`: 用户名，用于显示和识别用户
    - `role`: 用户角色，1为管理员，2为普通学员
    - `status`: 用户状态，1为正常，0为禁用
    - `last_login_time`: 上次登录时间
    - `created_at`: 创建时间
    - `updated_at`: 更新时间

#### 课程管理

##### 获取课程列表

- **URL**: `/api/v1/courses/list`
- **方法**: GET
- **权限**: 无需认证
- **查询参数**:
  - `page`: 页码，默认1
  - `page_size`: 每页条数，默认20
  - `keywords`: 搜索关键词（可选，多个关键词以空格分割）
  - `category_id`: 分类ID（可选）
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程列表获取成功",
    "data": {
      "total": 50,
      "courses": [
        {
          "id": 1,
          "title": "Go语言入门",
          "payment_methods": ["monthly", "yearly", "lifetime"],
          "price_monthly": 99.0,
          "price_yearly": 999.0,
          "price_lifetime": 1999.0,
          "description": "Go语言零基础入门课程",
          "cover_image": "https://example.com/cover/1.jpg",
          "status": 1,
          "created_by": 1,
          "created_by_name": "管理员",
          "created_at": "2023-05-01T10:00:00Z",
          "updated_at": "2023-05-01T10:00:00Z"
        },
        // ...更多课程
      ]
    }
  }
  ```

##### 获取课程详情（不包含课程视频播放URL）

- **URL**: `/api/v1/courses/detail/{id}`
- **方法**: GET
- **权限**: 无需认证
- **路径参数**:
  - `id`: 课程ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程信息获取成功",
    "data": {
      "id": 1,
      "title": "Go语言入门",
      "payment_methods": ["monthly", "yearly", "lifetime"],
      "price_monthly": 99.0,
      "price_yearly": 999.0,
      "price_lifetime": 1999.0,
      "description": "Go语言零基础入门课程",
      "cover_image": "https://example.com/cover/1.jpg",
      "video_name": "go-intro",
      "video_uid": "abc123",
      "video_suffix": "mp4",
      "status": 1,
      "created_by": 1,
      "created_by_name": "管理员",
      "created_at": "2023-05-01T10:00:00Z",
      "updated_at": "2023-05-01T10:00:00Z"
    }
  }
  ```
- **响应解释**:
    - `id`: 课程ID，系统自动分配
    - `title`: 课程标题
    - `payment_methods`: 支付方式，数组形式（monthly：月付，yearly：年付，lifetime：永久付），至少包含一种支付方式
    - `price_monthly`: 月付价格
    - `price_yearly`: 年付价格
    - `price_lifetime`: 永久付价格
    - `description`: 课程描述
    - `cover_image`: 课程封面图片URL
    - `video_name`: 课程视频标题（以英文逗号分隔多个视频）
    - `video_uid`: 课程视频唯一标识符（以英文逗号分隔多个视频）
    - `video_suffix`: 课程视频文件后缀名（以英文逗号分隔多个视频）
    - `status`: 课程状态，1为正常，0为禁用
    - `created_by`: 创建者用户ID
    - `created_by_name`: 创建者用户名
    - `created_at`: 创建时间
    - `updated_at`: 更新时间

##### 创建课程基础信息

- **URL**: `/api/v1/admin/courses`
- **方法**: POST
- **权限**: 需认证（仅管理员）
- **请求参数**:

  ```json
  {
    "title": "Python数据分析",
    "payment_methods": ["monthly", "yearly"],
    "price_monthly": 89.0,
    "price_yearly": 899.0,
    "price_lifetime": 0,
    "description": "Python数据分析从入门到精通"
  }
  ```
- **请求解释**:
    - `title`: 课程标题
    - `payment_methods`: 支付方式，数组形式（monthly：月付，yearly：年付，lifetime：永久付），必须包含至少一种支付方式
    - `price_monthly`: 月付价格（如果为0，则表示不提供）
    - `price_yearly`: 年付价格（如果为0，则表示不提供）
    - `price_lifetime`: 永久付价格（如果为0，则表示不提供）
    - `description`: 课程描述

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程创建成功",
    "data": {
      "id": 2
    }
  }
  ```
  - **响应解释**:
    - `id`: 课程ID，系统自动分配

##### 更新课程基础信息

- **URL**: `/api/v1/admin/courses/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "title": "Python数据分析（更新版）",
    "payment_methods": ["monthly", "yearly", "lifetime"],
    "price_monthly": 99.0,
    "price_yearly": 999.0,
    "price_lifetime": 1999.0,
    "description": "Python数据分析从入门到精通（更新版）"
  }
  ```
- **请求解释**:
    - `title`: 课程标题
    - `payment_methods`: 支付方式，数组形式（monthly：月付，yearly：年付，lifetime：永久付），至少包含一种支付方式
    - `price_monthly`: 月付价格（如果为0，则表示不提供）
    - `price_yearly`: 年付价格（如果为0，则表示不提供）
    - `price_lifetime`: 永久付价格（如果为0，则表示不提供）
    - `description`: 课程描述

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程更新成功",
    "data": null
  }
  ```

##### 删除课程

- **URL**: `/api/v1/admin/courses/{id}`
- **方法**: DELETE
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程删除成功",
    "data": null
  }
  ```

##### 获取用户已购买课程

- **URL**: `/api/v1/courses/purchased`
- **方法**: GET
- **权限**: 需认证（所有用户）
- **请求参数**：无
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": {
      "courses": [
        {
          "id": 1,
          "title": "Go语言入门",
          "description": "Go语言零基础入门课程"
        },
        // ...更多课程
      ],
      "expires_at": [
        "2024-05-01T10:00:00Z",
        // ...对应课程的过期时间
      ]
    }
  }
  ```
- **响应解释**:
    - `courses`: 已购买课程列表，每个元素包含课程ID、标题和描述
    - `expires_at`: 对应课程的过期时间列表，每个元素为ISO 8601格式的时间字符串，如果课程为永久付，则为0001-01-01T00:00:00Z

##### 获取用户发布的课程

- **URL**: `/api/v1/admin/courses/my-published`
- **方法**: GET
- **权限**: 需认证（仅管理员）
- **请求参数**：无
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": {
      "courses": [
        {
          "id": 1,
          "title": "Go语言入门",
          "description": "Go语言零基础入门课程"
        },
        // ...更多课程
      ]
    }
  }
  ```
- **响应解释**:
    - `courses`: 发布的课程列表，每个元素包含课程ID、标题和描述

##### 获取课程视频播放URL

- **URL**: `/api/v1/video`
- **方法**: GET
- **权限**: 需认证（仅已购买课程的用户或课程创建者）
- **查询参数**:
  - `course_id`: 课程ID
- **鉴权成功响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程视频播放URL获取成功",
    "data": {
      "is_owner": false,
      "expires_at": "2023-05-11T10:00:00Z",
      "file_name_to_url": {
        "go-intro.mp4": "https://example.com/video/1/go-intro.mp4?token=abc123"
      }
    }
  }
  ```
- **响应解释**:
    - `is_owner`: 是否为课程创建者
    - `expires_at`: 课程权限过期时间，ISO 8601格式的时间字符串，如果该用户已永久付款或是课程创建者，则为0001-01-01T00:00:00Z
    - `file_name_to_url`: 文件名到视频播放URL的映射，每个元素为文件名到URL的键值对
- **鉴权失败响应示例**:

  ```json
  {
    "code": 0,
    "msg": "操作成功",
    "data": null
  }
  ```
- **响应解释**:
    - `data`: 空值，无数据返回

##### 获取课程封面图片URL

- **URL**: `/api/v1/cover`
- **方法**: GET
- **权限**: 需认证（所有用户）
- **查询参数**:
  - `course_id`: 课程ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程封面图片URL获取成功",
    "data": {
      "url": "https://geekedu-xxx.oss-cn-hangzhou.aliyuncs.com/cover/1/cover.png"
    }
  }
  ```
- **响应解释**:
    - `url`: 课程封面图片预签名URL

##### 获取课程封面图片上传预签名URL

- **URL**: `/api/v1/admin/courses/init-upload/{id}`
- **方法**: POST
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "file_name": "cover.jpg",
    "content_type": "image/jpeg"
  }
  ```
- **请求解释**:
    - `file_name`: 封面图片文件名
    - `content_type`: 封面图片MIME类型

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "初始化上传预签名URL生成成功",
    "data": {
      "url": "https://example.com/upload/cover/1.jpg?token=abc123"
    }
  }
  ```

##### 更新数据库中的课程封面图片信息字段

- **URL**: `/api/v1/admin/courses/complete-upload-cover/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "file_name": "cover.jpg"
  }
  ```
- **请求解释**:
    - `file_name`: 封面图片文件名
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程封面图片更新成功",
    "data": null
  }
  ```

##### 获取分片上传视频的预签名URL

- **URL**: `/api/v1/admin/courses/init-multipart-upload/{id}`
- **方法**: POST
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "file_name": "example.mp4",
    "file_size": 102400000,
    "content_type": "video/mp4"
  }
  ```
- **请求解释**:
    - `file_name`: 视频文件名
    - `file_size`: 视频文件总大小，单位字节
    - `content_type`: 视频MIME类型

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程视频上传URL生成成功",
    "data": {
      "upload_id": "xxxxxxxx",
      "parts": [
        {
          "part_number": 1,
          "url": "https://example.com/upload/video/1/example.mp4?part=1&token=abc123",
          "method": "PUT"
        },
        // ...更多分片
      ]
    }
  }
  ```
- **响应解释**:
    - `upload_id`: 分片上传ID，后续完成分片上传时合并需要使用
    - `parts`: 分片上传预签名URL列表，每个元素包含分片号、上传预签名URL和HTTP方法

##### 合并上传的视频分片

- **URL**: `/api/v1/admin/courses/complete-multipart-upload/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "file_name": "example.mp4",
    "upload_id": "xxxxxxxx",
    "video_name": "Go语言入门视频"
  }
  ```
- **请求解释**:
    - `file_name`: 视频文件名，与初始化分片上传视频接口中的文件名一致
    - `upload_id`: 分片上传ID，从初始化分片上传视频接口获取
    - `video_name`: 视频标题，用户自定义，用于显示在课程详情页

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "上传合并完成",
    "data": null
  }
  ```

##### 更新数据库中的课程视频信息字段

- **URL**: `/api/v1/admin/courses/update-video-info/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "video_name": "Go语言入门视频",
    "video_uid": "abc123",
    "video_suffix": "mp4"
  }
  ```

- **请求解释**:
    - `video_name`: 视频标题，用户自定义，用于显示在课程详情页（多个视频以英文逗号分隔）
    - `video_uid`: 视频唯一标识符，用于在数据库中唯一标识该视频（多个视频以英文逗号分隔）
    - `video_suffix`: 视频文件后缀，用于确定视频文件类型（多个视频以英文逗号分隔）

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "视频信息更新成功",
    "data": null
  }
  ```

##### 绑定课程分类

- **URL**: `/api/v1/admin/courses/bind-categories/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "category_ids": [1, 2]
  }
  ```
- **请求解释**:
    - `category_ids`: 分类ID列表，用于绑定课程到多个分类（多个分类以英文逗号分隔）
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程绑定分类成功",
    "data": null
  }
  ```

##### 重新绑定课程分类

- **URL**: `/api/v1/admin/courses/rebind-categories/{id}`
- **方法**: PUT
- **权限**: 需认证（仅课程创建者）
- **路径参数**:
  - `id`: 课程ID
- **请求参数**:

  ```json
  {
    "category_ids": [2, 3]
  }
  ```
- **请求解释**:
    - `category_ids`: 分类ID列表，用于重新绑定课程到多个分类（多个分类以英文逗号分隔）
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "课程重新绑定分类成功",
    "data": null
  }
  ```

#### 分类管理

##### 获取分类列表

- **URL**: `/api/v1/categories`
- **方法**: GET
- **权限**: 无需认证
- **请求参数**: 无
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": [
      {
        "id": 1,
        "name": "编程语言",
        "description": "各种编程语言课程"
      },
      {
        "id": 2,
        "name": "前端开发",
        "description": "前端开发相关课程"
      },
      // ...更多分类
    ]
  }
  ```
- **响应解释**:
    - `id`: 分类ID
    - `name`: 分类名称
    - `description`: 分类描述

##### 创建分类

- **URL**: `/api/v1/admin/categories`
- **方法**: POST
- **权限**: 需认证（仅管理员）
- **请求参数**:

  ```json
  {
    "name": "后端开发",
    "description": "后端开发相关课程"
  }
  ```
- **请求解释**:
    - `name`: 分类名称，用户自定义，用于显示在分类列表页
    - `description`: 分类描述，用户自定义，用于显示在分类详情页
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "分类创建成功",
    "data": null
  }
  ```

##### 删除分类

- **URL**: `/api/v1/admin/categories/{id}`
- **方法**: DELETE
- **权限**: 需认证（仅管理员）
- **路径参数**:
  - `id`: 分类ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "分类删除成功",
    "data": null
  }
  ```

##### 获取当前课程分类

- **URL**: `/api/v1/admin/categories/by-course/{course_id}`
- **方法**: GET
- **权限**: 需认证（仅管理员）
- **路径参数**:
  - `course_id`: 课程ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "成功",
    "data": [
      "category_ids": [1, 2]
      // ...更多分类
    ]
  }
  ```
- **响应解释**:
    - `category_ids`: 分类ID列表，当前课程绑定的分类ID列表（多个分类以英文逗号分隔）

#### 订单管理

##### 创建订单

- **URL**: `/api/v1/orders`
- **方法**: POST
- **权限**: 需认证（所有用户）
- **请求参数**:

  ```json
  {
    "course_id": 1,
    "duration": 1,
    "amount": 99.0
  }
  ```
- **请求解释**:
    - `course_id`: 课程ID，用户购买的课程ID
    - `duration`: 购买时长，单位：月（永久购买设为-1）
    - `amount`: 订单金额，单位：元
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "订单创建成功",
    "data": {
      "order_number": "ORD2023051100000001"
    }
  }
  ```
- **响应解释**:
    - `order_number`: 订单编号，用于唯一标识该订单

##### 支付订单

- **URL**: `/api/v1/orders/pay`
- **方法**: POST
- **权限**: 需认证（所有用户）
- **请求参数**:

  ```json
  {
    "order_number": "ORD2023051100000001"
  }
  ```
- **请求解释**:
    - `order_number`: 订单编号，用户购买的订单编号
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "支付订单成功",
    "data": null
  }
  ```

##### 获取订单详情

- **URL**: `/api/v1/orders/detail/{order_number}`
- **方法**: GET
- **权限**: 需认证（订单创建者或管理员）
- **路径参数**:
  - `order_number`: 用户购买的订单编号
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "获取订单详情成功",
    "data": {
      "user_id": 1,
      "user_name": "张三",
      "user_email": "zhangsan@example.com",
      "course_id": 1,
      "course_title": "Go语言入门",
      "duration": 1,
      "amount": 99.0,
      "status": 1,
      "created_at": "2023-05-11T10:00:00Z"
    }
  }
  ```
- **响应解释**:
    - `user_id`: 用户ID，订单创建者的ID
    - `user_name`: 用户名，订单创建者的用户名
    - `user_email`: 用户邮箱，订单创建者的邮箱
    - `course_id`: 课程ID，用户购买的课程ID
    - `course_title`: 课程标题，用户购买的课程标题
    - `duration`: 购买时长，单位：月（永久购买设为-1）
    - `amount`: 订单金额，单位：元
    - `status`: 订单状态，1表示已支付，0表示未支付
    - `created_at`: 订单创建时间，格式为ISO 8601（例如：2023-05-11T10:00:00Z）

#### 题目管理

##### 创建题目

- **URL**: `/api/v1/admin/questions`
- **方法**: POST
- **权限**: 需认证（仅管理员）
- **请求参数**:

  ```json
  {
    "title": "Go语言基础题",
    "content": "以下哪个关键字用于声明常量？",
    "option_a": "var",
    "option_b": "const",
    "option_c": "let",
    "option_d": "define",
    "answer": ["B"],
    "type": "单选题",
    "language": ["Go"],
    "course_id": 1
  }
  ```
- **参数解释**:
    - `title`: 题目标题
    - `content`: 题目内容
    - `option_a`: 选项A
    - `option_b`: 选项B
    - `option_c`: 选项C（可选）
    - `option_d`: 选项D（可选）
    - `answer`: 答案数组，单选题为单个元素，多选题为多个元素
    - `type`: 题目类型（单选题/多选题/判断题）
    - `language`: 适用编程语言数组
    - `course_id`: 所属课程ID

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "题目创建成功",
    "data": {
      "id": 1
    }
  }
  ```

##### 更新题目

- **URL**: `/api/v1/admin/questions/{id}`
- **方法**: PUT
- **权限**: 需认证（仅题目创建者）
- **路径参数**:
  - `id`: 题目ID
- **请求参数**: 同创建题目
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "题目更新成功",
    "data": null
  }
  ```

##### 删除题目

- **URL**: `/api/v1/admin/questions/{id}`
- **方法**: DELETE
- **权限**: 需认证（仅题目创建者）
- **路径参数**:
  - `id`: 题目ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "题目删除成功",
    "data": null
  }
  ```

##### 获取题目列表

- **URL**: `/api/v1/admin/questions`
- **方法**: GET
- **权限**: 需认证（仅管理员）
- **查询参数**:
  - `page`: 页码，默认1
  - `page_size`: 每页条数，默认20
  - `course_id`: 课程ID（可选）
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "题目列表获取成功",
    "data": {
      "total": 50,
      "questions": [
        {
          "id": 1,
          "title": "Go语言基础题",
          "content": "以下哪个关键字用于声明常量？",
          "option_a": "var",
          "option_b": "const",
          "option_c": "let",
          "option_d": "define",
          "answer": ["B"],
          "type": "单选题",
          "language": ["Go"],
          "course_id": 1,
          "created_by": 1,
          "created_at": "2023-05-12T10:00:00Z",
          "updated_at": "2023-05-12T10:00:00Z"
        }
      ]
    }
  }
  ```

##### 按课程ID获取题目

- **URL**: `/api/v1/questions/by-course/{course_id}`
- **方法**: GET
- **权限**: 需认证（已购买课程的用户或课程创建者）
- **路径参数**:
  - `course_id`: 课程ID
- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "题目获取成功",
    "data": {
      "questions": [
        {
          "id": 1,
          "title": "Go语言基础题",
          "content": "以下哪个关键字用于声明常量？",
          "option_a": "var",
          "option_b": "const",
          "option_c": "let",
          "option_d": "define",
          "answer": ["B"],
          "type": "单选题",
          "language": ["Go"],
          "course_id": 1
        }
      ]
    }
  }
  ```

##### AI 生成题目

- **URL**: `/api/v1/admin/questions/ai-generate`
- **方法**: POST
- **权限**: 需认证（仅管理员）
- **请求参数**:

  ```json
  {
    "count": 5,
    "type": "单选题",
    "difficulty": "中等",
    "language": ["Go", "Python"],
    "course_id": 1,
    "additional_requirements": "重点考察并发编程"
  }
  ```
- **参数解释**:
    - `count`: 生成题目数量
    - `type`: 题目类型（单选题/多选题/判断题）
    - `difficulty`: 难度级别（简单/中等/困难）
    - `language`: 适用编程语言数组
    - `course_id`: 所属课程ID
    - `additional_requirements`: 额外要求（可选）

- **响应示例**:

  ```json
  {
    "code": 0,
    "msg": "AI生成题目成功",
    "data": {
      "questions": [
        {
          "title": "Go并发编程题",
          "content": "以下哪个是Go语言中用于并发的关键字？",
          "option_a": "async",
          "option_b": "await",
          "option_c": "go",
          "option_d": "thread",
          "answer": ["C"],
          "type": "单选题",
          "language": ["Go"]
        }
      ]
    }
  }
  ```

## 数据库设计

### 概览

- **数据库名称**: `geekedu`
- **数据库表**:
    - `users`: 用户表（用于鉴权、用户管理）
    - `courses`: 课程表（课程信息）
    - `categories`: 分类表（课程分类）
    - `orders`: 订单表（用户购买订单）
    - `course_category_relation`: 课程分类关联表（课程与分类的多对多关系）
    - `expiry`: 用户已购课程有效期表（记录用户购买课程的有效期）
    - `questions`: 题目表（AI生成的题目信息）

### 数据库建表脚本

```sql
-- 设置字符集
SET NAMES utf8mb4;
SET CHARACTER SET utf8mb4;

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS geekedu DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE geekedu;

-- 用户表（用于鉴权）
CREATE TABLE IF NOT EXISTS `users` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `email` VARCHAR(100) NOT NULL COMMENT '邮箱(登录账号)',
  `username` VARCHAR(100) NOT NULL COMMENT '姓名',
  `password` VARCHAR(255) NOT NULL COMMENT '密码(加密存储)',
  `role` TINYINT NOT NULL DEFAULT 2 COMMENT '角色(1:管理员,2:普通用户)',
  `last_login_time` DATETIME DEFAULT NULL COMMENT '上次登录时间',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:禁用,1:启用)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_email` (`email`),
  UNIQUE KEY `idx_username` (`username`),
  KEY `idx_role` (`role`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 课程表
CREATE TABLE IF NOT EXISTS `courses` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '课程ID',
  `title` VARCHAR(255) NOT NULL COMMENT '课程标题',
  `payment_methods` SET('monthly','yearly','lifetime') NOT NULL COMMENT '支付方式',
  `price_monthly` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程月付价格',
  `price_yearly` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程年付价格',
  `price_lifetime` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程永久价格',
  `description` TEXT COMMENT '课程简介',
  `cover_image` VARCHAR(1000) DEFAULT NULL COMMENT '封面图URL',
  `cover_path` VARCHAR(255) DEFAULT NULL COMMENT '课程封面图在OSS的存储路径',
  `cover_expire_at` TIMESTAMP DEFAULT NULL COMMENT '课程封面图URL过期时间',
  `video_name` TEXT COMMENT '课程视频文件名',
  `video_uid` TEXT COMMENT '课程视频在OSS的唯一标识符',
  `video_suffix` TEXT COMMENT '课程视频文件后缀',
  `duration` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '课程时长(分钟)',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:下架,1:上架)',
  `created_by` INT UNSIGNED NOT NULL COMMENT '创建者用户ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程表';

-- 分类表
CREATE TABLE IF NOT EXISTS `categories` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分类ID',
  `name` VARCHAR(100) NOT NULL COMMENT '分类名称',
  `description` TEXT COMMENT '分类描述',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='分类表';

-- 课程-分类关系表
CREATE TABLE IF NOT EXISTS `course_category_relation` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID',
  `category_id` INT UNSIGNED NOT NULL COMMENT '分类ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_course_category` (`course_id`, `category_id`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_course_id` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程-分类关系表';

-- 订单表
CREATE TABLE IF NOT EXISTS `orders` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '订单ID',
  `order_number` VARCHAR(50) NOT NULL COMMENT '订单编号',
  `user_id` INT UNSIGNED NOT NULL COMMENT '用户ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID', 
  `duration` INT NOT NULL COMMENT '购买时长(天数)',
  `amount` DECIMAL(10,2) NOT NULL COMMENT '订单金额',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '订单状态(0:未支付,1:已支付,2:已取消)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_order_number` (`order_number`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_course_id` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单表';

-- 用户已购课程有效期表
CREATE TABLE IF NOT EXISTS `expiry` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `user_id` INT UNSIGNED NOT NULL COMMENT '用户ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID',
  `valid_until` TIMESTAMP COMMENT '有效期至, 为空则永久有效',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:禁用, 1:有效)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_course` (`user_id`, `course_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户已购课程有效期表';

-- 题目表
CREATE TABLE IF NOT EXISTS `questions` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '题目ID',
  `title` VARCHAR(255) NOT NULL COMMENT '题目标题',
  `content` TEXT COMMENT '题目内容',
  `option_a` VARCHAR(255) COMMENT '选项A',
  `option_b` VARCHAR(255) COMMENT '选项B',
  `option_c` VARCHAR(255) COMMENT '选项C',
  `option_d` VARCHAR(255) COMMENT '选项D',
  `answer` JSON COMMENT '答案(JSON数组)',
  `type` VARCHAR(50) NOT NULL COMMENT '题目类型(单选题/多选题/判断题)',
  `language` JSON COMMENT '适用语言(JSON数组)',
  `course_id` INT UNSIGNED NOT NULL COMMENT '所属课程ID',
  `created_by` INT UNSIGNED NOT NULL COMMENT '创建者用户ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_course_id` (`course_id`),
  KEY `idx_created_by` (`created_by`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题目表';

-- 向分类表插入初始数据 (暂时没有写创建分类的页面, 所以先手动插入)
INSERT INTO `categories` (`name`, `description`) VALUES
('C语言', '关于C语言的课程'),
('Python', '关于Python的课程'),
('Go语言', '关于Go语言的课程'),
('React', '关于React的课程'),
('Docker', '关于Docker的课程'),
('计算机', '关于计算机的课程'),
('编程', '关于编程的课程');
```

## OSS配置截图

### 防盗链配置
![OSS防盗链配置](screenshots/防盗链配置.png)

### 跨域配置
![OSS跨域配置](screenshots/跨域配置.png)

### RAM访问控制配置
![RAM访问控制配置](screenshots/RAM访问控制配置.png)

## 更新日志

### v1.2.0 (2026-05-12)

#### 新增功能

**AI 智能出题**
- 集成 AI 服务，支持智能生成题目
- 支持单选题、多选题、判断题等多种题型
- 可指定题目数量、难度级别和编程语言
- 支持自定义额外要求，生成个性化题目
- 新增题目管理页面，支持题目的增删改查
- 题目与课程关联，方便课程创建者管理

**题目管理功能**
- 前端新增 AI 生成题目模态框组件
- 新增题目管理页面，支持题目列表展示和编辑
- 后端实现题目管理的完整 gRPC 服务和 HTTP 接口
- 数据库新增 questions 表存储题目信息

#### 数据库变更

- 新增 `questions` 表，包含题目标题、内容、选项、答案、类型、适用语言等字段
- 题目支持 JSON 格式存储答案和适用语言数组

#### API 接口

新增题目管理相关接口：
- `POST /api/v1/admin/questions` - 创建题目
- `PUT /api/v1/admin/questions/{id}` - 更新题目
- `DELETE /api/v1/admin/questions/{id}` - 删除题目
- `GET /api/v1/admin/questions` - 获取题目列表
- `GET /api/v1/questions/by-course/{course_id}` - 按课程ID获取题目
- `POST /api/v1/admin/questions/ai-generate` - AI 生成题目

---

### v1.1.0 (2026-05-11)

#### 新增功能

**消息队列集成**
- 集成 RabbitMQ 消息队列，实现事件驱动架构
- 新增三个事件队列：订单支付、用户注册、视频上传
- 实现消息发布者和消费者框架
- 支持消息持久化、手动确认、自动重试（最多5次）
- 配置死信队列机制，处理失败消息

**邮件服务**
- 新增 SMTP 邮件服务，支持 TLS 加密
- 用户注册成功：发送欢迎邮件
- 订单支付成功：发送支付确认邮件和课程访问指南
- 视频上传完成：通知课程创建者
- 邮件模板采用 HTML 格式，包含动态内容

**异步处理优化**
- 订单支付流程优化：核心业务同步处理，邮件发送异步化
- 用户注册流程优化：用户创建同步，欢迎邮件异步发送
- 视频上传流程优化：分片合并同步，通知异步发送

#### Bug 修复

**前端状态管理**
- 修复登录后用户头像不立即显示的问题
- 原因：Login.jsx 未保存用户信息到 localStorage，App.jsx 只在组件挂载时读取一次
- 解决方案：
  - Login.jsx 登录成功后保存用户信息到 localStorage
  - App.jsx 添加 storage 事件监听器和自定义事件监听器
  - 支持跨标签页状态同步
- 相关文件：`frontend/src/pages/Login.jsx:22-26`, `frontend/src/App.jsx:33-63`

**SMTP 邮件发送**
- 修复 SMTP 发送邮件时 "503 Send command mailfrom first" 错误
- 原因：SMTP MAIL FROM 命令接收到 "GeekEdu <email@example.com>" 格式，而非纯邮箱地址
- 解决方案：
  - 新增 `extractEmailAddress()` 方法，从 "Name <email>" 格式中提取纯邮箱地址
  - 在 `sendEmailWithTLS()` 方法中调用该方法处理发件人地址
- 相关文件：`logic-server/service/email_service.go:194-236`

#### 改进

**架构优化**
- 更新系统架构图，新增 RabbitMQ 消息队列组件
- 完善消息队列拓扑设计文档
- 新增事件流程说明和错误处理策略文档

**部署配置**
- Docker Compose 新增 RabbitMQ 服务（端口 5672, 15672）
- 新增 RabbitMQ 环境变量配置
- 新增 SMTP 邮件服务环境变量配置
- 完善 Docker 工作流说明文档

**文档更新**
- 更新 README.md，新增 RabbitMQ 和邮件服务说明
- 更新 system-design.md，新增消息队列架构章节
- 新增 Docker 工作流说明，区分代码修改和配置修改的部署流程
- 新增核心功能特性章节，说明异步消息队列架构优势

#### 技术栈

- **消息队列**：RabbitMQ 3.13 (management-alpine)
- **Go 依赖**：github.com/rabbitmq/amqp091-go v1.10.0
- **邮件协议**：SMTP with STARTTLS (端口 587)

#### 性能提升

- 订单支付响应时间：从 ~500ms 降低到 ~100ms（邮件发送异步化）
- 系统可用性提升：邮件服务故障不影响核心业务流程
- 支持削峰填谷：高流量时消息队列缓冲请求

---

### v1.0.0 (初始版本)

- 基础功能：用户认证、课程管理、订单管理
- 前后端分离架构：React + Go (Gin + gRPC)
- 对象存储集成：阿里云 OSS
- 数据库：MySQL 8.0
- 容器化部署：Docker + Docker Compose
