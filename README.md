# 浊水楼台图书管理系统
[**中文**](./README.md) | [**English**](./README_EN.md)

一个基于 Go + Gin + Gorm 开发的轻量级图书馆管理系统，采用 B/S 架构，支持图书管理、借阅管理、用户管理等功能。

## 免费体验
- [浊水楼台图书管理系统](http://lms.zslt-official.com)

## 功能特性

### 图书管理
- 图书入库、编辑、删除
- 按书名、作者、ISBN 关键字模糊查询
- 图书详情及当前借阅状态查看

### 借阅管理
- 借书：用户借阅图书，生成借阅记录
- 还书：归还图书，更新借阅记录
- 借阅记录查询

### 用户管理
- 用户注册、登录（JWT 认证）
- 用户角色管理（管理员/普通用户）
- 用户列表、删除

### 统计功能
- 图书借阅排行榜
- 用户借阅统计
- 总体借阅统计

## 技术栈

- **后端**：Go 1.25.8 + Gin + Gorm
- **数据库**：MySQL / SQLite
- **前端**：Bootstrap 5 + 原生 JavaScript
- **认证**：JWT (JSON Web Token)
- **日志**：Uber Zap

## 项目结构

```
LibraryManagementSystem/
├── conf/                  # 配置文件
├── core/                  # 核心模块
│   ├── captcha/          # 验证码模块
│   ├── conf/             # 配置初始化
│   ├── hash/             # 密码哈希
│   ├── httpserv/         # HTTP 服务
│   ├── jwt/              # JWT 认证
│   ├── log/              # 日志模块
│   ├── middleware/       # 中间件
│   ├── repository/       # 数据访问层
│   └── validate/         # 数据验证
├── docs/                  # 文档
├── pkg/                   # 公共包
│   ├── errors/           # 错误处理
│   └── model/            # 数据模型
├── src/frontend/          # 前端资源
└── main.go               # 程序入口
```

## 快速开始

### 环境要求

- Go 1.25.8+
- MySQL 5.7+ 或 SQLite
- Git

### 安装部署

1. 克隆项目
```bash
git clone https://github.com/ZSLTChenXiYin/LibraryManagementSystem.git
cd LibraryManagementSystem
```

2. 配置数据库

编辑 `conf/lms.conf.yaml` 文件，配置数据库连接：

```yaml
database:
  driver: "mysql"
  dsn: "root:password@tcp(127.0.0.1:3306)/lms?charset=utf8mb4&parseTime=True&loc=Local"
```

3. 安装依赖

```bash
go mod tidy
```

4. 运行项目

```bash
go run main.go init.go
```

5. 访问系统

打开浏览器访问 http://localhost:8080

## 业务规则

| 规则 | 描述 |
|------|------|
| 借阅限制 | 一本图书同一时间只能被一个用户借阅 |
| 借阅数量 | 用户最多同时借阅 5 本图书 |
| 借阅期限 | 默认 30 天 |
| 删除条件 | 用户删除前必须归还所有图书 |

## API 接口

详见 [接口文档](./docs/图书馆管理系统HTTP服务接口文档.md)

## 技术文档

- [需求分析与软件设计](./docs/需求分析与软件设计.md)
- [AI辅助开发过程记录](./docs/AI辅助开发过程记录.md)

## 许可证

本项目仅供学习交流使用。
