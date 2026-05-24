package captcha

func GenerateEmailContent(captcha string) (string, error) {
	return captcha_template_generator.Generate(captcha)
}

func SendEmail(email string, content string) error {
	return email_sender.Send(email, content)
}
