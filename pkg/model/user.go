package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Username     string  `gorm:"type:varchar(255);not null;comment:用户名"`
	Email        string  `gorm:"type:varchar(255);uniqueIndex;comment:电子邮箱"`
	PasswordHash string  `gorm:"type:varchar(255);not null;comment:密码哈希"`
	Permission   uint    `gorm:"comment:权限"` // （reader: 0/admin: 1）
	Phone        *string `gorm:"type:varchar(255);comment:联系电话"`
	MaxBorrow    uint    `gorm:"default:5;comment:最大借阅数量"`
	BorrowCount  uint    `gorm:"default:0;comment:当前已借数量"`

	ExpiredAt   time.Time
	LastLoginAt time.Time
}
