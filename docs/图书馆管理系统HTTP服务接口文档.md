# 图书馆管理系统 HTTP 服务接口文档

## 概述

本文档描述了图书馆管理系统的所有HTTP服务接口。接口分为两大类：**用户API** (`/api`) 和 **管理员API** (`/admin`)。

**服务器地址**: `http://{host}:{port}`

**认证方式**: 除公开接口外，所有接口需要在请求头中携带JWT Token进行身份验证。

```
Authorization: Bearer {jwt_token}
```

**通用错误响应**:

| HTTP状态码 | 说明 |
|-----------|------|
| 400 | 请求参数解析失败 / 请求参数验证失败 / 服务调用失败 |
| 401 | 未授权（Token无效或已过期） |
| 403 | 权限不足 |

---

## 一、用户API (/api)

### 1.1 公开接口

#### 健康检查
- **接口**: `GET /api/health`
- **说明**: 服务健康检查
- **认证**: 不需要
- **请求**: 无
- **响应**: `200 OK` (空响应)

---

#### 发送邮箱验证码
- **接口**: `POST /api/captcha/email`
- **说明**: 向指定邮箱发送验证码
- **认证**: 不需要
- **请求体**:
```json
{
  "email": "user@example.com",
  "type": 0
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| email | string | 是 | 邮箱地址 |
| type | uint | 是 | 验证码类型 (0: 注册, 1: 登录, 2: 重置密码) |

- **响应**: `200 OK`

---

### 1.2 用户认证接口

#### 用户注册
- **接口**: `POST /api/user/register`
- **说明**: 注册新用户
- **认证**: 不需要
- **请求体**:
```json
{
  "username": "zhangsan",
  "email": "user@example.com",
  "password": "password123",
  "captcha": "1234",
  "phone": "13800138000"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 (1-255字符) |
| email | string | 是 | 邮箱地址 |
| password | string | 是 | 密码 (1-64字符) |
| captcha | string | 是 | 邮箱验证码 (4位) |
| phone | string | 否 | 手机号 (1-255字符) |

- **响应**: `200 OK`

---

#### 用户登录
- **接口**: `POST /api/user/login`
- **说明**: 用户登录，支持密码登录或验证码登录
- **认证**: 不需要
- **请求体 (密码登录)**:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```
- **请求体 (验证码登录)**:
```json
{
  "email": "user@example.com",
  "captcha": "1234"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| email | string | 是 | 邮箱地址 |
| password | string | 条件必填 | 密码登录时必填 (与captcha二选一) |
| captcha | string | 条件必填 | 验证码登录时必填 (与password二选一) |

- **响应**: `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "last_login_at": 1748064000
}
```
| 字段 | 类型 | 说明 |
|------|------|------|
| token | string | JWT访问令牌 |
| last_login_at | int64 | 上次登录时间 (Unix时间戳) |

---

### 1.3 需要认证的用户接口

#### 刷新令牌
- **接口**: `POST /api/user/refresh`
- **说明**: 刷新JWT访问令牌
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求**: 无请求体
- **响应**: `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "last_login_at": 1748064000
}
```

---

#### 用户登出
- **接口**: `POST /api/user/logout`
- **说明**: 用户登出
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求**: 无请求体
- **响应**: `200 OK`

---

#### 获取用户信息
- **接口**: `GET /api/user/info`
- **说明**: 获取当前登录用户的信息
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **响应**: `200 OK`
```json
{
  "username": "zhangsan",
  "email": "user@example.com",
  "phone": "13800138000",
  "max_borrow": 5,
  "borrow_count": 2,
  "last_login_at": 1748064000
}
```
| 字段 | 类型 | 说明 |
|------|------|------|
| username | string | 用户名 |
| email | string | 邮箱 |
| phone | string | 手机号 |
| max_borrow | uint | 最大借书数量 |
| borrow_count | uint | 当前借书数量 |
| last_login_at | int64 | 上次登录时间 (Unix时间戳) |

---

#### 更新用户信息
- **接口**: `PUT /api/user/update`
- **说明**: 更新当前用户的信息
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "phone": "13800138000"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| phone | string | 否 | 手机号 (1-255字符) |

- **响应**: `200 OK`

---

#### 修改用户密码
- **接口**: `PUT /api/user/password`
- **说明**: 修改当前用户的密码
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "old_password": "oldpassword123",
  "new_password": "newpassword123",
  "captcha": "1234"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| old_password | string | 是 | 旧密码 (1-64字符) |
| new_password | string | 是 | 新密码 (1-64字符) |
| captcha | string | 是 | 邮箱验证码 (4位) |

- **响应**: `200 OK`

---

#### 删除用户账户
- **接口**: `DELETE /api/user/delete`
- **说明**: 删除当前用户账户
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求**: 无请求体
- **响应**: `200 OK`

---

### 1.4 图书借阅接口

#### 借阅图书
- **接口**: `POST /api/book/borrow`
- **说明**: 借阅指定ISBN的图书
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "isbn": "9787123456789"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| isbn | string | 是 | 图书ISBN (13位) |

- **响应**: `200 OK`

---

#### 续借图书
- **接口**: `PUT /api/book/renew`
- **说明**: 续借指定ISBN的图书，续借后到期时间延长一个月
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "isbn": "9787123456789"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| isbn | string | 是 | 图书ISBN (13位) |

- **响应**: `200 OK`

---

#### 归还图书
- **接口**: `PUT /api/book/return`
- **说明**: 归还指定ISBN的图书
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "isbn": "9787123456789"
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| isbn | string | 是 | 图书ISBN (13位) |

- **响应**: `200 OK`

---

#### 获取借阅历史
- **接口**: `GET /api/book/history`
- **说明**: 获取当前用户的借阅历史记录
- **认证**: 需要
- **请求头**: `Authorization: Bearer {token}`
- **响应**: `200 OK`
```json
[
  {
    "title": "Go语言实战",
    "author": "张三",
    "isbn": "9787123456789",
    "category": "计算机",
    "borrow_at": 1748064000,
    "due_at": 1748659200,
    "return_at": 1748572800,
    "renew_count": 1
  }
]
```
| 字段 | 类型 | 说明 |
|------|------|------|
| title | string | 书名 |
| author | string | 作者 |
| isbn | string | ISBN |
| category | string | 分类 |
| borrow_at | int64 | 借阅时间 (Unix时间戳) |
| due_at | int64 | 应还时间 (Unix时间戳) |
| return_at | int64 | 实际归还时间 (Unix时间戳，未归还为0) |
| renew_count | uint | 续借次数 |

---

### 1.5 统计接口

#### 热门图书排行榜
- **接口**: `GET /api/statistics/hot`
- **说明**: 获取借阅次数最多的图书排行榜（Top 10）
- **认证**: 不需要
- **响应**: `200 OK`
```json
[
  {
    "title": "Go语言实战",
    "author": "张三",
    "isbn": "9787123456789",
    "category": "计算机",
    "total_copies": 10,
    "available_copies": 3,
    "borrow_count": 42
  }
]
```
| 字段 | 类型 | 说明 |
|------|------|------|
| title | string | 书名 |
| author | string | 作者 |
| isbn | string | ISBN |
| category | string | 分类 |
| total_copies | uint | 总副本数 |
| available_copies | uint | 可借副本数 |
| borrow_count | uint | 累计借阅次数 |

---

## 二、管理员API (/admin)

**所有管理员接口均需要认证，且用户必须具有管理员权限。**

### 2.1 健康检查

#### 管理员健康检查
- **接口**: `GET /admin/health`
- **说明**: 管理员健康检查，验证管理员身份
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **请求**: 无
- **响应**: `200 OK`

---

### 2.2 图书管理接口

#### 添加图书
- **接口**: `POST /admin/book/add`
- **说明**: 添加新图书到系统
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "title": "Go语言实战",
  "author": "张三",
  "isbn": "9787123456789",
  "category": "计算机",
  "total_copies": 10,
  "available_copies": 10
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 书名 (1-255字符) |
| author | string | 是 | 作者 (1-255字符) |
| isbn | string | 是 | ISBN (13位) |
| category | string | 是 | 分类 (1-255字符) |
| total_copies | uint | 是 | 总副本数 |
| available_copies | uint | 是 | 可借副本数 |

- **响应**: `200 OK`

---

#### 获取图书列表
- **接口**: `GET /admin/book/list`
- **说明**: 分页获取图书列表
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **Query参数**:
```
/admin/book/list?page=1&size=10
```
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | uint | 是 | 页码 (最小为1) |
| size | uint | 是 | 每页数量 (1-100) |

- **响应**: `200 OK`
```json
[
  {
    "id": 1,
    "title": "Go语言实战",
    "author": "张三",
    "isbn": "9787123456789",
    "category": "计算机",
    "total_copies": 10,
    "available_copies": 3,
    "created_at": 1748064000,
    "updated_at": 1748064000
  }
]
```
| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 图书ID |
| title | string | 书名 |
| author | string | 作者 |
| isbn | string | ISBN |
| category | string | 分类 |
| total_copies | uint | 总副本数 |
| available_copies | uint | 可借副本数 |
| created_at | int64 | 创建时间 (Unix时间戳) |
| updated_at | int64 | 更新时间 (Unix时间戳) |

---

#### 获取图书详情
- **接口**: `GET /admin/book/info`
- **说明**: 获取指定图书的详细信息
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **Query参数**:
```
/admin/book/info?book_id=1
```
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| book_id | uint | 是 | 图书ID (最小为1) |

- **响应**: `200 OK`
```json
{
  "title": "Go语言实战",
  "author": "张三",
  "isbn": "9787123456789",
  "category": "计算机",
  "total_copies": 10,
  "available_copies": 3,
  "borrow_count": 42,
  "created_at": 1748064000,
  "updated_at": 1748064000
}
```
| 字段 | 类型 | 说明 |
|------|------|------|
| title | string | 书名 |
| author | string | 作者 |
| isbn | string | ISBN |
| category | string | 分类 |
| total_copies | uint | 总副本数 |
| available_copies | uint | 可借副本数 |
| borrow_count | uint | 累计借阅次数 |
| created_at | int64 | 创建时间 (Unix时间戳) |
| updated_at | int64 | 更新时间 (Unix时间戳) |

---

#### 更新图书信息
- **接口**: `PUT /admin/book/update`
- **说明**: 更新指定图书的信息
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **请求体**:
```json
{
  "book_id": 1,
  "title": "Go语言实战(第2版)",
  "author": "张三",
  "isbn": "9787123456789",
  "category": "计算机",
  "total_copies": 15,
  "available_copies": 8
}
```
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| book_id | uint | 是 | 图书ID |
| title | string | 否 | 书名 (1-255字符) |
| author | string | 否 | 作者 (1-255字符) |
| isbn | string | 否 | ISBN (13位) |
| category | string | 否 | 分类 (1-255字符) |
| total_copies | uint | 否 | 总副本数 |
| available_copies | uint | 否 | 可借副本数 |

- **响应**: `200 OK`

---

#### 删除图书
- **接口**: `DELETE /admin/book/delete`
- **说明**: 从系统中删除指定图书
- **认证**: 需要 (管理员权限)
- **请求头**: `Authorization: Bearer {token}`
- **Query参数**:
```
/admin/book/delete?book_id=1
```
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| book_id | uint | 是 | 图书ID (最小为1) |

- **响应**: `200 OK`

---

## 三、接口汇总表

### 3.1 公开接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/health | 健康检查 |
| POST | /api/captcha/email | 发送邮箱验证码 |
| POST | /api/user/register | 用户注册 |
| POST | /api/user/login | 用户登录 |
| GET | /api/statistics/hot | 热门图书排行榜 |

### 3.2 需要认证的用户接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/user/refresh | 刷新令牌 |
| POST | /api/user/logout | 用户登出 |
| GET | /api/user/info | 获取用户信息 |
| PUT | /api/user/update | 更新用户信息 |
| PUT | /api/user/password | 修改密码 |
| DELETE | /api/user/delete | 删除用户账户 |
| POST | /api/book/borrow | 借阅图书 |
| PUT | /api/book/renew | 续借图书 |
| PUT | /api/book/return | 归还图书 |
| GET | /api/book/history | 获取借阅历史 |

### 3.3 管理员接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /admin/health | 管理员健康检查 |
| POST | /admin/book/add | 添加图书 |
| GET | /admin/book/list | 获取图书列表 |
| GET | /admin/book/info | 获取图书详情 |
| PUT | /admin/book/update | 更新图书信息 |
| DELETE | /admin/book/delete | 删除图书 |

---

## 四、验证码类型说明

| 类型值 | 说明 |
|--------|------|
| 0 | 注册验证码 |
| 1 | 登录验证码 |
| 2 | 重置密码验证码 |

---

## 五、错误信息说明

| 错误信息 | 说明 |
|---------|------|
| 请求参数解析失败 | 请求体JSON格式错误或字段类型不匹配 |
| 请求参数验证失败 | 请求参数不符合验证规则 |
| 邮箱验证服务调用失败 | 发送验证码或验证失败 |
| 用户注册服务调用失败 | 用户创建失败 |
| 用户登录服务调用失败 | 登录验证失败 |
| 用户刷新服务调用失败 | 令牌刷新失败 |
| 用户登出服务调用失败 | 登出操作失败 |
| 用户信息获取服务调用失败 | 获取用户信息失败 |
| 用户更新服务调用失败 | 更新用户信息失败 |
| 用户密码更新服务调用失败 | 密码修改失败 |
| 用户删除服务调用失败 | 账户删除失败 |
| 借阅图书服务调用失败 | 借书操作失败 |
| 续借图书服务调用失败 | 续借操作失败 |
| 还书图书服务调用失败 | 还书操作失败 |
| 图书借阅历史服务调用失败 | 获取借阅历史失败 |
| 健康检查服务调用失败 | 健康检查失败 |
| 添加图书服务调用失败 | 添加图书失败 |
| 图书列表服务调用失败 | 获取图书列表失败 |
| 图书信息服务调用失败 | 获取图书详情失败 |
| 更新图书服务调用失败 | 更新图书失败 |
| 删除图书服务调用失败 | 删除图书失败 |

---

*文档生成时间: 2026-05-24*
