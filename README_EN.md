# Zhuoshuiloutai Library Management System
[**中文**](./README.md) | [**English**](./README_EN.md)

A lightweight library management system built with Go + Gin + Gorm, featuring B/S architecture with book management, borrowing management, and user management capabilities.

## Free Trial
- [Zhuoshui Loutai Library Management System](http://lms.zslt-official.com)

## Features

### Book Management
- Add, edit, and delete books
- Search by title, author, or ISBN keywords
- View book details and current borrowing status

### Borrowing Management
- Borrow books with automatic record generation
- Return books with record updates
- Query borrowing history

### User Management
- User registration and login (JWT authentication)
- User role management (Admin/Reader)
- User list and deletion

### Statistics
- Book borrowing leaderboard
- User borrowing statistics
- Overall borrowing statistics

## Tech Stack

- **Backend**: Go 1.25.8 + Gin + Gorm
- **Database**: MySQL / SQLite
- **Frontend**: Bootstrap 5 + Vanilla JavaScript
- **Authentication**: JWT (JSON Web Token)
- **Logging**: Uber Zap

## Project Structure

```
LibraryManagementSystem/
├── conf/                  # Configuration files
├── core/                  # Core modules
│   ├── captcha/          # CAPTCHA module
│   ├── conf/             # Config initialization
│   ├── hash/             # Password hashing
│   ├── httpserv/         # HTTP server
│   ├── jwt/              # JWT authentication
│   ├── log/              # Logging module
│   ├── middleware/       # Middleware
│   ├── repository/       # Data access layer
│   └── validate/         # Data validation
├── docs/                  # Documentation
├── pkg/                   # Shared packages
│   ├── errors/           # Error handling
│   └── model/            # Data models
├── src/frontend/          # Frontend resources
└── main.go               # Entry point
```

## Quick Start

### Requirements

- Go 1.25.8+
- MySQL 5.7+ or SQLite
- Git

### Installation

1. Clone the repository
```bash
git clone https://github.com/ZSLTChenXiYin/LibraryManagementSystem.git
cd LibraryManagementSystem
```

2. Configure database

Edit `conf/lms.yaml` to set up your database connection:

```yaml
database:
  driver: "mysql"
  dsn: "root:password@tcp(127.0.0.1:3306)/cloudlib?charset=utf8mb4&parseTime=True&loc=Local"
```

3. Install dependencies

```bash
go mod tidy
```

4. Run the project

```bash
go run main.go init.go
```

5. Access the system

Open your browser and visit http://localhost:8080

## Business Rules

| Rule | Description |
|------|-------------|
| Borrowing Limit | A book can only be borrowed by one user at a time |
| User Limit | Users can borrow up to 5 books simultaneously |
| Borrowing Period | Default is 30 days |
| Deletion Condition | Users must return all books before deletion |

## API Documentation

See [API Documentation](./docs/图书馆管理系统HTTP服务接口文档.md) (Chinese)

## Technical Documentation

- [Requirements Analysis & Software Design](./docs/需求分析与软件设计.md)
- [AI-Assisted Development Process](./docs/AI辅助开发过程记录.md) (Chinese)

## License

This project is for educational purposes only.
