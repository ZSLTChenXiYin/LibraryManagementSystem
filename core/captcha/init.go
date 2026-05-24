package captcha

import (
	"LibraryManagementSystem/core/conf"

	"github.com/ZSLTChenXiYin/MyGO/captcha"
	"github.com/ZSLTChenXiYin/MyGO/email"
)

const (
	CAPTCHA_LENGTH = 4
)

var (
	captcha_generator          *captcha.CaptchaGenerator
	captcha_template_generator *captcha.CaptchaTemplateGenerator
	email_sender               *email.EmailSender
)

func Init() error {
	captcha_generator = captcha.NewCaptchaGenerator(CAPTCHA_LENGTH)

	captcha_template_generator = captcha.NewCaptchaTemplateGenerator()
	captcha_template_generator.Use(captcha.CAPTCHA_TEMPLATE)

	email_sender = email.NewEmailSender(
		conf.Conf(),
		conf.Conf().EmailConfig.SenderEmail,
		"【云库】验证码",
	)

	return nil
}
