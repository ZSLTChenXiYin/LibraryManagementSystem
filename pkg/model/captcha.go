package model

import (
	"time"

	"gorm.io/gorm"
)

type EmailCaptcha struct {
	gorm.Model

	Email       string     `gorm:"type:varchar(255);not null;comment:邮箱"`
	Captcha     string     `gorm:"type:char(4);not null;comment:验证码"`
	CaptchaType uint       `gorm:"comment:验证码类型"`
	UsedAt      *time.Time `gorm:"comment:使用时间"`
}
