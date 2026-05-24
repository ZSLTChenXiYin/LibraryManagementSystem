package model

import (
	"time"

	"gorm.io/gorm"
)

type Borrow struct {
	gorm.Model

	UserID     uint       `gorm:"not null;index:idx_user_id;comment:用户ID"`
	BookID     uint       `gorm:"not null;index:idx_book_id;comment:图书ID"`
	BorrowAt   time.Time  `gorm:"not null;index:idx_borrow_at;comment:借阅时间"`
	DueAt      time.Time  `gorm:"not null;index:idx_due_at;comment:应还时间"`
	ReturnAt   *time.Time `gorm:"index:idx_return_at;comment:归还时间"`
	RenewCount uint       `gorm:"default:0;comment:续借次数"`
}
