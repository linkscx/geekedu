# GeekEdu 系统设计文档

## 目录
- [1. 系统架构图 (生产环境：Docker容器)](#系统架构图-生产环境docker容器)
- [2. API 接口设计](#api-接口设计)
- [3. 数据库设计](#数据库设计)
- [4. OSS配置截图](#oss配置截图)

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
            end
            DAO[数据访问层]
        end

        subgraph DBContainer ["数据库容器 (MySQL)"]
            MySQL[(MySQL 数据库)]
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
    
    %% 样式
    style User fill:#f9f,stroke:#333,stroke-width:2px
    style Nginx fill:#bbf,stroke:#333,stroke-width:2px
    style GinServer fill:#bfb,stroke:#333,stroke-width:2px
    style GRPCServer fill:#fbb,stroke:#333,stroke-width:2px
    style MySQL fill:#ff9,stroke:#333,stroke-width:2px
    style Services fill:#ffb,stroke:#333,stroke-width:2px
    style OSSService fill:#ffb,stroke:#333,stroke-width:2px
    style OSS fill:#bef,stroke:#333,stroke-width:2px
```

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

-- 向分类表插入初始数据 (暂时没有写创建分类的页面, 所以暂时手动插入)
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
