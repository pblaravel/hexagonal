package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"user-registration-service/internal/domain"

	"github.com/gin-gonic/gin"
)

// MockRegistrationService - мок для сервиса регистрации
type MockRegistrationService struct {
	registerUser func(email, password, name string) (*domain.User, error)
}

func (m *MockRegistrationService) RegisterUser(email, password, name string) (*domain.User, error) {
	if m.registerUser != nil {
		return m.registerUser(email, password, name)
	}
	return nil, errors.New("метод не реализован")
}

func TestRegistrationHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    RegisterRequest
		setupMock      func(*MockRegistrationService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "успешная регистрация",
			requestBody: RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "Тестовый пользователь",
			},
			setupMock: func(mock *MockRegistrationService) {
				mock.registerUser = func(email, password, name string) (*domain.User, error) {
					return &domain.User{
						ID:    "test-id",
						Email: email,
						Name:  name,
					}, nil
				}
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "неверный email",
			requestBody: RegisterRequest{
				Email:    "invalid-email",
				Password: "password123",
				Name:     "Тестовый пользователь",
			},
			setupMock:      func(mock *MockRegistrationService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Неверные данные запроса",
		},
		{
			name: "короткий пароль",
			requestBody: RegisterRequest{
				Email:    "test@example.com",
				Password: "123",
				Name:     "Тестовый пользователь",
			},
			setupMock:      func(mock *MockRegistrationService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Неверные данные запроса",
		},
		{
			name: "пустое имя",
			requestBody: RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "",
			},
			setupMock:      func(mock *MockRegistrationService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Неверные данные запроса",
		},
		{
			name: "ошибка сервиса",
			requestBody: RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "Тестовый пользователь",
			},
			setupMock: func(mock *MockRegistrationService) {
				mock.registerUser = func(email, password, name string) (*domain.User, error) {
					return nil, errors.New("пользователь уже существует")
				}
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "пользователь уже существует",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем мок сервиса
			mockService := &MockRegistrationService{}
			tt.setupMock(mockService)

			// Создаем обработчик
			handler := NewRegistrationHandler(mockService)

			// Создаем Gin контекст
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// Создаем JSON запрос
			jsonData, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			c.Request = req

			// Выполняем запрос
			handler.Register(c)

			// Проверяем статус код
			if w.Code != tt.expectedStatus {
				t.Errorf("Register() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			// Проверяем ответ
			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Не удалось распарсить ответ: %v", err)
			}

			if tt.expectedError != "" {
				if errorMsg, exists := response["error"]; !exists {
					t.Error("Ожидалась ошибка в ответе")
				} else if !contains(errorMsg.(string), tt.expectedError) {
					t.Errorf("Register() error = %v, want %v", errorMsg, tt.expectedError)
				}
			} else {
				// Проверяем успешный ответ
				if response["id"] == nil {
					t.Error("Ожидался ID в ответе")
				}
				if response["email"] != tt.requestBody.Email {
					t.Errorf("Register() email = %v, want %v", response["email"], tt.requestBody.Email)
				}
				if response["name"] != tt.requestBody.Name {
					t.Errorf("Register() name = %v, want %v", response["name"], tt.requestBody.Name)
				}
				if response["message"] != "Пользователь успешно зарегистрирован" {
					t.Errorf("Register() message = %v, want %v", response["message"], "Пользователь успешно зарегистрирован")
				}
			}
		})
	}
}

func TestNewRegistrationHandler(t *testing.T) {
	mockService := &MockRegistrationService{}
	handler := NewRegistrationHandler(mockService)

	if handler == nil {
		t.Error("NewRegistrationHandler() вернул nil")
	}

	if handler.registrationService != mockService {
		t.Error("registrationService не установлен корректно")
	}
}

// Вспомогательная функция для проверки содержания строки
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			func() bool {
				for i := 1; i <= len(s)-len(substr); i++ {
					if s[i:i+len(substr)] == substr {
						return true
					}
				}
				return false
			}())))
}
