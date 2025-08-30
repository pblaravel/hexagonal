package ports

// EmailService определяет интерфейс для отправки email
type EmailService interface {
	SendWelcomeEmail(to, name string) error
	SendRegistrationConfirmation(to, name string) error
}
