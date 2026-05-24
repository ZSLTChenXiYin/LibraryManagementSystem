package repository

import (
	"time"

	"LibraryManagementSystem/pkg/errors"
	"LibraryManagementSystem/pkg/model"

	"gorm.io/gorm"
)

func CreateUser(username string, email string, password_hash string, permission uint, phone *string) error {
	m := model.User{
		Username:     username,
		Email:        email,
		PasswordHash: password_hash,
		Permission:   permission,
		Phone:        phone,

		ExpiredAt:   time.Now(),
		LastLoginAt: time.Now(),
	}

	return repo.DB().Create(&m).Error
}

func FirstUser(id uint) (*model.User, error) {
	m := &model.User{}

	if err := repo.DB().First(&m, id).Error; err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	return m, nil
}

func FirstUserByEmail(email string) (*model.User, error) {
	m := &model.User{}

	if err := repo.DB().Where("email = ?", email).First(&m).Error; err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	return m, nil
}

func PluckUserExpiredAt(id uint) (time.Time, error) {
	var expired_at time.Time

	if err := repo.DB().Model(&model.User{}).Where("id = ?", 1).Pluck("expired_at", &expired_at).Error; err != nil {
		return time.Time{}, errors.NewNonStandardError(err)
	}

	return expired_at, nil
}

func UpdatesUserLoginInfo(id uint, expired_at time.Time, last_login_at time.Time) error {
	um := map[string]any{}
	if !expired_at.IsZero() {
		um["expired_at"] = expired_at
	}
	if !last_login_at.IsZero() {
		um["last_login_at"] = last_login_at
	}

	return repo.DB().Model(&model.User{
		Model: gorm.Model{
			ID: id,
		},
	}).Updates(um).Error
}

func UpdatesUserInfo(id uint, phone *string, permission int, max_borrow int, borrow_count int) error {
	um := map[string]any{}
	if phone != nil {
		um["phone"] = *(phone)
	}
	if permission != -1 {
		um["permission"] = permission
	}
	if max_borrow != -1 {
		um["max_borrow"] = max_borrow
	}
	if borrow_count != -1 {
		um["borrow_count"] = borrow_count
	}
	return repo.DB().Model(&model.User{}).
		Where("id = ?", id).
		Updates(um).Error
}

func UpdatesUserPasswordHash(id uint, password_hash string) error {
	return repo.DB().Model(&model.User{
		Model: gorm.Model{
			ID: id,
		},
	}).Update("password_hash", password_hash).Error
}

func DeleteUser(id uint) error {
	return repo.DB().Delete(&model.User{
		Model: gorm.Model{
			ID: id,
		},
	}).Error
}
