package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	httphandler "user-registration-service/internal/adapters/http"
	"user-registration-service/internal/adapters/postgres"
	"user-registration-service/internal/adapters/smtp"
	"user-registration-service/internal/application"
	"user-registration-service/internal/infrastructure"

	"github.com/gin-gonic/gin"
)

// TestSetup создает тестовое окружение
func TestSetup(t *testing.T) *gin.Engine {
	// Устанавливаем тестовые переменные окружения
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "password")
	os.Setenv("DB_NAME", "user_registration_test")
	os.Setenv("DB_SSL_MODE", "disable")
	os.Setenv("SMTP_HOST", "smtp.test.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USERNAME", "test@test.com")
	os.Setenv("SMTP_PASSWORD", "testpassword")
	os.Setenv("SMTP_FROM", "test@test.com")

	// Подключаемся к тестовой базе данных
	db, err := infrastructure.NewPostgresConnection()
	if err != nil {
		t.Skipf("Пропускаем интеграционный тест: не удалось подключиться к БД: %v", err)
	}

	// Инициализируем репозиторий
	userRepo := postgres.NewPostgresUserRepository(db)

	// Создаем таблицу пользователей
	if err := userRepo.EnsureUserTable(); err != nil {
		t.Fatalf("Не удалось создать таблицу пользователей: %v", err)
	}

	// Инициализируем SMTP сервис
	emailService := smtp.NewSMTPEmailService()

	// Создаем сервис регистрации
	registrationService := application.NewRegistrationService(userRepo, emailService)

	// Создаем HTTP обработчик
	handler := httphandler.NewRegistrationHandler(registrationService)

	// Настраиваем маршруты
	router := httphandler.SetupRoutes(handler)

	return router
}

func TestIntegration_RegisterUser(t *testing.T) {
	router := TestSetup(t)
	if router == nil {
		return
	}

	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		expectedStatus int
		expectedFields []string
	}{
		{
			name: "успешная регистрация",
			requestBody: map[string]interface{}{
				"email":    "integration@test.com",
				"password": "password123",
				"name":     "Интеграционный тест",
			},
			expectedStatus: http.StatusCreated,
			expectedFields: []string{"id", "email", "name", "message"},
		},
		{
			name: "неверный email",
			requestBody: map[string]interface{}{
				"email":    "invalid-email",
				"password": "password123",
				"name":     "Тест",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name: "короткий пароль",
			requestBody: map[string]interface{}{
				"email":    "test@example.com",
				"password": "123",
				"name":     "Тест",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем JSON запрос
			jsonData, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			// Создаем response recorder
			w := httptest.NewRecorder()

			// Выполняем запрос
			router.ServeHTTP(w, req)

			// Проверяем статус код
			if w.Code != tt.expectedStatus {
				t.Errorf("RegisterUser() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			// Проверяем ответ
			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Не удалось распарсить ответ: %v", err)
			}

			// Проверяем наличие ожидаемых полей
			for _, field := range tt.expectedFields {
				if _, exists := response[field]; !exists {
					t.Errorf("Ожидалось поле '%s' в ответе", field)
				}
			}
		})
	}
}

func TestIntegration_HealthCheck(t *testing.T) {
	router := TestSetup(t)
	if router == nil {
		return
	}

	// Создаем запрос
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	// Выполняем запрос
	router.ServeHTTP(w, req)

	// Проверяем статус код
	if w.Code != http.StatusOK {
		t.Errorf("HealthCheck() status = %v, want %v", w.Code, http.StatusOK)
	}

	// Проверяем ответ
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Не удалось распарсить ответ: %v", err)
	}

	// Проверяем поля ответа
	if status, exists := response["status"]; !exists || status != "OK" {
		t.Errorf("HealthCheck() status = %v, want OK", status)
	}

	if message, exists := response["message"]; !exists || message == "" {
		t.Errorf("HealthCheck() message пустой")
	}
}

func TestIntegration_DuplicateRegistration(t *testing.T) {
	router := TestSetup(t)
	if router == nil {
		return
	}

	// Первая регистрация
	requestBody := map[string]interface{}{
		"email":    "duplicate@test.com",
		"password": "password123",
		"name":     "Первый пользователь",
	}

	jsonData, _ := json.Marshal(requestBody)
	req1 := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonData))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	// Проверяем, что первая регистрация прошла успешно
	if w1.Code != http.StatusCreated {
		t.Errorf("Первая регистрация failed: status = %v", w1.Code)
	}

	// Вторая регистрация с тем же email
	req2 := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonData))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	// Проверяем, что вторая регистрация завершилась ошибкой
	if w2.Code != http.StatusBadRequest {
		t.Errorf("Вторая регистрация должна была завершиться ошибкой: status = %v", w2.Code)
	}

	// Проверяем сообщение об ошибке
	var response map[string]interface{}
	if err := json.Unmarshal(w2.Body.Bytes(), &response); err != nil {
		t.Fatalf("Не удалось распарсить ответ: %v", err)
	}

	if errorMsg, exists := response["error"]; !exists {
		t.Error("Ожидалась ошибка в ответе")
	} else if errorMsg != "пользователь с таким email уже существует" {
		t.Errorf("Неожиданное сообщение об ошибке: %v", errorMsg)
	}
}
