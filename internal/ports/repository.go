package ports

import "user-registration-service/internal/domain"

// UserRepository определяет интерфейс для работы с пользователями
type UserRepository interface {
	Save(user *domain.User) error
	FindByEmail(email string) (*domain.User, error)
	FindByID(id string) (*domain.User, error)
	ExistsByEmail(email string) (bool, error)
}
