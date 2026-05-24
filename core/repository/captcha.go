package repository

import (
	"time"

	"LibraryManagementSystem/pkg/model"

	"gorm.io/gorm"
)

func CreateEmailCaptcha(email string, captcha string, captcha_type uint) error {
	m := model.EmailCaptcha{
		Email:       email,
		Captcha:     captcha,
		CaptchaType: captcha_type,
	}

	return repo.DB().Create(&m).Error
}

// 根据邮箱和验证码类型获取未使用过的验证码
func FindEmailCaptcha(email string, captcha_type uint) ([]model.EmailCaptcha, error) {
	var m []model.EmailCaptcha

	if err := repo.DB().Where("email = ? AND captcha_type = ? AND used_at IS NULL", email, captcha_type).Find(&m).Error; err != nil {
		return nil, err
	}

	return m, nil
}

// 使用验证码
func UpdatesEmailCaptchaUsedAt(id uint) error {
	return repo.DB().Model(&model.EmailCaptcha{
		Model: gorm.Model{
			ID: id,
		},
	}).Updates(map[string]any{
		"used_at": time.Now(),
	}).Error
}
