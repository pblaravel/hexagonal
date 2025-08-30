package application

import (
	"errors"
	"testing"
	"user-registration-service/internal/domain"
)

// MockUserRepository - мок для репозитория пользователей
type MockUserRepository struct {
	users     map[string]*domain.User
	emails    map[string]bool
	saveErr   error
	existsErr error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:  make(map[string]*domain.User),
		emails: make(map[string]bool),
	}
}

func (m *MockUserRepository) Save(user *domain.User) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.users[user.ID] = user
	m.emails[user.Email] = true
	return nil
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	if user, exists := m.users[email]; exists {
		return user, nil
	}
	return nil, errors.New("пользователь не найден")
}

func (m *MockUserRepository) FindByID(id string) (*domain.User, error) {
	if user, exists := m.users[id]; exists {
		return user, nil
	}
	return nil, errors.New("пользователь не найден")
}

func (m *MockUserRepository) ExistsByEmail(email string) (bool, error) {
	if m.existsErr != nil {
		return false, m.existsErr
	}
	return m.emails[email], nil
}

// MockEmailService - мок для email сервиса
type MockEmailService struct {
	sendWelcomeErr error
	sendConfirmErr error
}

func NewMockEmailService() *MockEmailService {
	return &MockEmailService{}
}

func (m *MockEmailService) SendWelcomeEmail(to, name string) error {
	return m.sendWelcomeErr
}

func (m *MockEmailService) SendRegistrationConfirmation(to, name string) error {
	return m.sendConfirmErr
}

func TestRegistrationService_RegisterUser(t *testing.T) {
	tests := []struct {
		name           string
		email          string
		password       string
		nameStr        string
		setupMocks     func(*MockUserRepository, *MockEmailService)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name:     "успешная регистрация пользователя",
			email:    "test@example.com",
			password: "password123",
			nameStr:  "Тестовый пользователь",
			setupMocks: func(repo *MockUserRepository, emailSvc *MockEmailService) {
				// Настройка моков для успешной регистрации
			},
			wantErr: false,
		},
		{
			name:     "пользователь уже существует",
			email:    "existing@example.com",
			password: "password123",
			nameStr:  "Существующий пользователь",
			setupMocks: func(repo *MockUserRepository, emailSvc *MockEmailService) {
				repo.emails["existing@example.com"] = true
			},
			wantErr:        true,
			expectedErrMsg: "пользователь с таким email уже существует",
		},
		{
			name:     "ошибка при проверке существования пользователя",
			email:    "test@example.com",
			password: "password123",
			nameStr:  "Тестовый пользователь",
			setupMocks: func(repo *MockUserRepository, emailSvc *MockEmailService) {
				repo.existsErr = errors.New("ошибка базы данных")
			},
			wantErr:        true,
			expectedErrMsg: "ошибка базы данных",
		},
		{
			name:     "ошибка при сохранении пользователя",
			email:    "test@example.com",
			password: "password123",
			nameStr:  "Тестовый пользователь",
			setupMocks: func(repo *MockUserRepository, emailSvc *MockEmailService) {
				repo.saveErr = errors.New("ошибка сохранения")
			},
			wantErr:        true,
			expectedErrMsg: "ошибка сохранения",
		},
		{
			name:     "ошибка email сервиса не прерывает регистрацию",
			email:    "test@example.com",
			password: "password123",
			nameStr:  "Тестовый пользователь",
			setupMocks: func(repo *MockUserRepository, emailSvc *MockEmailService) {
				emailSvc.sendWelcomeErr = errors.New("ошибка отправки email")
			},
			wantErr: false, // Регистрация должна пройти успешно
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем моки
			mockRepo := NewMockUserRepository()
			mockEmailSvc := NewMockEmailService()

			// Настраиваем моки
			if tt.setupMocks != nil {
				tt.setupMocks(mockRepo, mockEmailSvc)
			}

			// Создаем сервис
			service := NewRegistrationService(mockRepo, mockEmailSvc)

			// Выполняем тест
			user, err := service.RegisterUser(tt.email, tt.password, tt.nameStr)

			// Проверяем результат
			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if tt.expectedErrMsg != "" && err.Error() != tt.expectedErrMsg {
					t.Errorf("RegisterUser() error message = %v, want %v", err.Error(), tt.expectedErrMsg)
				}
				return
			}

			// Проверяем, что пользователь создан корректно
			if user == nil {
				t.Error("RegisterUser() вернул nil пользователя")
				return
			}

			if user.Email != tt.email {
				t.Errorf("RegisterUser() user.Email = %v, want %v", user.Email, tt.email)
			}

			if user.Name != tt.nameStr {
				t.Errorf("RegisterUser() user.Name = %v, want %v", user.Name, tt.nameStr)
			}

			// Проверяем, что пользователь сохранен в репозитории
			if !mockRepo.emails[tt.email] {
				t.Error("Пользователь не был сохранен в репозитории")
			}
		})
	}
}

func TestNewRegistrationService(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockEmailSvc := NewMockEmailService()

	service := NewRegistrationService(mockRepo, mockEmailSvc)

	if service == nil {
		t.Error("NewRegistrationService() вернул nil")
	}

	if service.userRepo != mockRepo {
		t.Error("userRepo не установлен корректно")
	}

	if service.emailService != mockEmailSvc {
		t.Error("emailService не установлен корректно")
	}
}
