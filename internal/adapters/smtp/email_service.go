package smtp

import (
	"fmt"
	"net/smtp"
	"os"
)

// SMTPEmailService реализует интерфейс EmailService для SMTP
type SMTPEmailService struct {
	host     string
	port     string
	username string
	password string
	from     string
}

// NewSMTPEmailService создает новый экземпляр SMTP сервиса
func NewSMTPEmailService() *SMTPEmailService {
	return &SMTPEmailService{
		host:     os.Getenv("SMTP_HOST"),
		port:     os.Getenv("SMTP_PORT"),
		username: os.Getenv("SMTP_USERNAME"),
		password: os.Getenv("SMTP_PASSWORD"),
		from:     os.Getenv("SMTP_FROM"),
	}
}

// SendWelcomeEmail отправляет приветственное письмо
func (s *SMTPEmailService) SendWelcomeEmail(to, name string) error {
	subject := "Добро пожаловать!"
	body := fmt.Sprintf(`
		<h2>Добро пожаловать, %s!</h2>
		<p>Спасибо за регистрацию в нашем сервисе.</p>
		<p>Мы рады приветствовать вас в нашей системе!</p>
	`, name)

	return s.sendEmail(to, subject, body)
}

// SendRegistrationConfirmation отправляет подтверждение регистрации
func (s *SMTPEmailService) SendRegistrationConfirmation(to, name string) error {
	subject := "Подтверждение регистрации"
	body := fmt.Sprintf(`
		<h2>Подтверждение регистрации</h2>
		<p>Уважаемый %s,</p>
		<p>Ваша регистрация была успешно завершена.</p>
		<p>Теперь вы можете использовать все возможности нашего сервиса.</p>
	`, name)

	return s.sendEmail(to, subject, body)
}

// sendEmail отправляет email через SMTP
func (s *SMTPEmailService) sendEmail(to, subject, body string) error {
	auth := smtp.PlainAuth("", s.username, s.password, s.host)

	message := fmt.Sprintf("To: %s\r\n"+
		"From: %s\r\n"+
		"Subject: %s\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n"+
		"\r\n"+
		"%s\r\n", to, s.from, subject, body)

	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	return smtp.SendMail(addr, auth, s.from, []string{to}, []byte(message))
}
