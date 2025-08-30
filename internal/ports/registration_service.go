package ports

import "user-registration-service/internal/domain"

// RegistrationServicePort определяет интерфейс для сервиса регистрации
type RegistrationServicePort interface {
	RegisterUser(email, password, name string) (*domain.User, error)
}
