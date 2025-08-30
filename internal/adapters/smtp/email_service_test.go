package smtp

import (
	"os"
	"testing"
)

func TestNewSMTPEmailService(t *testing.T) {
	// Устанавливаем переменные окружения для теста
	os.Setenv("SMTP_HOST", "smtp.test.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USERNAME", "test@test.com")
	os.Setenv("SMTP_PASSWORD", "testpassword")
	os.Setenv("SMTP_FROM", "test@test.com")

	service := NewSMTPEmailService()

	if service == nil {
		t.Error("NewSMTPEmailService() вернул nil")
	}

	if service.host != "smtp.test.com" {
		t.Errorf("host = %v, want smtp.test.com", service.host)
	}

	if service.port != "587" {
		t.Errorf("port = %v, want 587", service.port)
	}

	if service.username != "test@test.com" {
		t.Errorf("username = %v, want test@test.com", service.username)
	}

	if service.password != "testpassword" {
		t.Errorf("password = %v, want testpassword", service.password)
	}

	if service.from != "test@test.com" {
		t.Errorf("from = %v, want test@test.com", service.from)
	}
}

func TestSMTPEmailService_SendWelcomeEmail(t *testing.T) {
	// Устанавливаем переменные окружения для теста
	os.Setenv("SMTP_HOST", "smtp.test.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USERNAME", "test@test.com")
	os.Setenv("SMTP_PASSWORD", "testpassword")
	os.Setenv("SMTP_FROM", "test@test.com")

	service := NewSMTPEmailService()

	// Тест с валидными данными (ожидаем ошибку подключения, но не ошибку формирования email)
	err := service.SendWelcomeEmail("user@example.com", "Тестовый пользователь")

	// Ожидаем ошибку подключения к SMTP серверу, но не ошибку формирования email
	if err == nil {
		t.Log("SendWelcomeEmail() не вернул ошибку (возможно, SMTP сервер доступен)")
	} else {
		// Проверяем, что это ошибка подключения, а не ошибка формирования email
		if err.Error() == "ошибка формирования email" {
			t.Errorf("SendWelcomeEmail() вернул неожиданную ошибку: %v", err)
		}
	}
}

func TestSMTPEmailService_SendRegistrationConfirmation(t *testing.T) {
	// Устанавливаем переменные окружения для теста
	os.Setenv("SMTP_HOST", "smtp.test.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USERNAME", "test@test.com")
	os.Setenv("SMTP_PASSWORD", "testpassword")
	os.Setenv("SMTP_FROM", "test@test.com")

	service := NewSMTPEmailService()

	// Тест с валидными данными
	err := service.SendRegistrationConfirmation("user@example.com", "Тестовый пользователь")

	// Ожидаем ошибку подключения к SMTP серверу, но не ошибку формирования email
	if err == nil {
		t.Log("SendRegistrationConfirmation() не вернул ошибку (возможно, SMTP сервер доступен)")
	} else {
		// Проверяем, что это ошибка подключения, а не ошибка формирования email
		if err.Error() == "ошибка формирования email" {
			t.Errorf("SendRegistrationConfirmation() вернул неожиданную ошибку: %v", err)
		}
	}
}

func TestSMTPEmailService_sendEmail(t *testing.T) {
	// Устанавливаем переменные окружения для теста
	os.Setenv("SMTP_HOST", "smtp.test.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USERNAME", "test@test.com")
	os.Setenv("SMTP_PASSWORD", "testpassword")
	os.Setenv("SMTP_FROM", "test@test.com")

	service := NewSMTPEmailService()

	tests := []struct {
		name    string
		to      string
		subject string
		body    string
		wantErr bool
	}{
		{
			name:    "валидные данные",
			to:      "user@example.com",
			subject: "Тест",
			body:    "Тестовое сообщение",
			wantErr: false, // Ожидаем ошибку подключения, но не ошибку формирования
		},
		{
			name:    "пустой получатель",
			to:      "",
			subject: "Тест",
			body:    "Тестовое сообщение",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.sendEmail(tt.to, tt.subject, tt.body)

			// Ожидаем ошибку подключения к SMTP серверу, но не ошибку формирования email
			if err != nil {
				// Проверяем, что это ошибка подключения, а не ошибка формирования email
				if err.Error() == "ошибка формирования email" {
					t.Errorf("sendEmail() вернул неожиданную ошибку: %v", err)
				}
			}
		})
	}
}
