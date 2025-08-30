package application

import (
	"errors"
	"user-registration-service/internal/domain"
	"user-registration-service/internal/ports"
)

// RegistrationService содержит бизнес-логику регистрации пользователей
type RegistrationService struct {
	userRepo     ports.UserRepository
	emailService ports.EmailService
}

// NewRegistrationService создает новый экземпляр сервиса регистрации
func NewRegistrationService(userRepo ports.UserRepository, emailService ports.EmailService) *RegistrationService {
	return &RegistrationService{
		userRepo:     userRepo,
		emailService: emailService,
	}
}

// RegisterUser регистрирует нового пользователя
func (s *RegistrationService) RegisterUser(email, password, name string) (*domain.User, error) {
	// Проверяем, что пользователь с таким email не существует
	exists, err := s.userRepo.ExistsByEmail(email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("пользователь с таким email уже существует")
	}

	// Создаем нового пользователя
	user, err := domain.NewUser(email, password, name)
	if err != nil {
		return nil, err
	}

	// Сохраняем пользователя в базу данных
	err = s.userRepo.Save(user)
	if err != nil {
		return nil, err
	}

	// Отправляем приветственное письмо
	err = s.emailService.SendWelcomeEmail(user.Email, user.Name)
	if err != nil {
		// Логируем ошибку, но не прерываем процесс регистрации
		// В реальном приложении здесь можно использовать логгер
	}

	return user, nil
}
