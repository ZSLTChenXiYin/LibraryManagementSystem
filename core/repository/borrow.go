package repository

import (
	"LibraryManagementSystem/pkg/errors"
	"LibraryManagementSystem/pkg/model"
	"time"

	"gorm.io/gorm"
)

func CreateBorrow(user_id uint, book_id uint) error {
	m := model.Borrow{
		UserID:   user_id,
		BookID:   book_id,
		BorrowAt: time.Now(),
		DueAt:    time.Now().AddDate(0, 1, 0),
	}

	return repo.DB().Create(&m).Error
}

// 查询第一条未归还的借阅记录
func FirstBorrowByUserIDAndBookID(user_id uint, book_id uint) (*model.Borrow, error) {
	m := &model.Borrow{}
	if err := repo.DB().Where("user_id = ? AND book_id = ? AND return_at IS NULL", user_id, book_id).First(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

// 更新借阅记录
func UpdatesBorrowInfo(id uint, due_at *time.Time, return_at *time.Time, renew_count int) error {
	um := map[string]any{}
	if due_at != nil {
		um["due_at"] = due_at
	}
	if return_at != nil {
		um["return_at"] = return_at
	}
	if renew_count != -1 {
		um["renew_count"] = renew_count
	}
	return repo.DB().Model(&model.Borrow{
		Model: gorm.Model{
			ID: id,
		},
	}).Updates(um).Error
}

func FindBorrow(user_id uint) ([]model.Borrow, error) {
	var m []model.Borrow
	err := repo.DB().Where("user_id = ?", user_id).Find(&m).Error
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	return m, nil
}

func CountBookBorrow(book_id uint) (uint, error) {
	var count int64

	err := repo.DB().Model(&model.Borrow{}).
		Where("book_id = ?", book_id).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return uint(count), nil
}
