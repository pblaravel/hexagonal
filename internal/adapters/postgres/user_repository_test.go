package postgres

import (
	"database/sql"
	"os"
	"testing"
	"user-registration-service/internal/domain"
	"user-registration-service/internal/infrastructure"
)

// TestDB создает тестовую базу данных
func TestDB(t *testing.T) *sql.DB {
	// Устанавливаем тестовые переменные окружения
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "password")
	os.Setenv("DB_NAME", "user_registration_test")
	os.Setenv("DB_SSL_MODE", "disable")

	db, err := infrastructure.NewPostgresConnection()
	if err != nil {
		t.Skipf("Пропускаем тест PostgreSQL: не удалось подключиться к БД: %v", err)
	}

	return db
}

func TestNewPostgresUserRepository(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	if repo == nil {
		t.Error("NewPostgresUserRepository() вернул nil")
	}

	if repo.db != db {
		t.Error("db не установлен корректно")
	}
}

func TestPostgresUserRepository_EnsureUserTable(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	// Удаляем таблицу, если она существует
	db.Exec("DROP TABLE IF EXISTS users")

	// Создаем таблицу
	err := repo.EnsureUserTable()
	if err != nil {
		t.Errorf("EnsureUserTable() error = %v", err)
	}

	// Проверяем, что таблица создана
	var tableExists bool
	err = db.QueryRow("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'users')").Scan(&tableExists)
	if err != nil {
		t.Errorf("Ошибка проверки существования таблицы: %v", err)
	}

	if !tableExists {
		t.Error("Таблица users не была создана")
	}
}

func TestPostgresUserRepository_Save(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	// Создаем таблицу
	err := repo.EnsureUserTable()
	if err != nil {
		t.Fatalf("Не удалось создать таблицу: %v", err)
	}

	// Очищаем таблицу
	db.Exec("DELETE FROM users")

	// Создаем тестового пользователя
	user, err := domain.NewUser("test@example.com", "password123", "Тестовый пользователь")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя: %v", err)
	}

	// Сохраняем пользователя
	err = repo.Save(user)
	if err != nil {
		t.Errorf("Save() error = %v", err)
	}

	// Проверяем, что пользователь сохранен
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", user.Email).Scan(&count)
	if err != nil {
		t.Errorf("Ошибка проверки сохранения: %v", err)
	}

	if count != 1 {
		t.Errorf("Ожидался 1 пользователь, найдено %d", count)
	}
}

func TestPostgresUserRepository_FindByEmail(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	// Создаем таблицу
	err := repo.EnsureUserTable()
	if err != nil {
		t.Fatalf("Не удалось создать таблицу: %v", err)
	}

	// Очищаем таблицу
	db.Exec("DELETE FROM users")

	// Создаем и сохраняем тестового пользователя
	originalUser, err := domain.NewUser("find@example.com", "password123", "Пользователь для поиска")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя: %v", err)
	}

	err = repo.Save(originalUser)
	if err != nil {
		t.Fatalf("Не удалось сохранить пользователя: %v", err)
	}

	// Ищем пользователя по email
	foundUser, err := repo.FindByEmail("find@example.com")
	if err != nil {
		t.Errorf("FindByEmail() error = %v", err)
	}

	if foundUser == nil {
		t.Error("FindByEmail() вернул nil")
		return
	}

	// Проверяем поля пользователя
	if foundUser.Email != originalUser.Email {
		t.Errorf("FindByEmail() email = %v, want %v", foundUser.Email, originalUser.Email)
	}

	if foundUser.Name != originalUser.Name {
		t.Errorf("FindByEmail() name = %v, want %v", foundUser.Name, originalUser.Name)
	}

	if foundUser.ID != originalUser.ID {
		t.Errorf("FindByEmail() id = %v, want %v", foundUser.ID, originalUser.ID)
	}

	// Проверяем поиск несуществующего пользователя
	_, err = repo.FindByEmail("nonexistent@example.com")
	if err == nil {
		t.Error("FindByEmail() должен вернуть ошибку для несуществующего пользователя")
	}
}

func TestPostgresUserRepository_FindByID(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	// Создаем таблицу
	err := repo.EnsureUserTable()
	if err != nil {
		t.Fatalf("Не удалось создать таблицу: %v", err)
	}

	// Очищаем таблицу
	db.Exec("DELETE FROM users")

	// Создаем и сохраняем тестового пользователя
	originalUser, err := domain.NewUser("findbyid@example.com", "password123", "Пользователь для поиска по ID")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя: %v", err)
	}

	err = repo.Save(originalUser)
	if err != nil {
		t.Fatalf("Не удалось сохранить пользователя: %v", err)
	}

	// Ищем пользователя по ID
	foundUser, err := repo.FindByID(originalUser.ID)
	if err != nil {
		t.Errorf("FindByID() error = %v", err)
	}

	if foundUser == nil {
		t.Error("FindByID() вернул nil")
		return
	}

	// Проверяем поля пользователя
	if foundUser.ID != originalUser.ID {
		t.Errorf("FindByID() id = %v, want %v", foundUser.ID, originalUser.ID)
	}

	if foundUser.Email != originalUser.Email {
		t.Errorf("FindByID() email = %v, want %v", foundUser.Email, originalUser.Email)
	}

	// Проверяем поиск несуществующего пользователя
	_, err = repo.FindByID("nonexistent-id")
	if err == nil {
		t.Error("FindByID() должен вернуть ошибку для несуществующего пользователя")
	}
}

func TestPostgresUserRepository_ExistsByEmail(t *testing.T) {
	db := TestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	// Создаем таблицу
	err := repo.EnsureUserTable()
	if err != nil {
		t.Fatalf("Не удалось создать таблицу: %v", err)
	}

	// Очищаем таблицу
	db.Exec("DELETE FROM users")

	// Проверяем несуществующего пользователя
	exists, err := repo.ExistsByEmail("nonexistent@example.com")
	if err != nil {
		t.Errorf("ExistsByEmail() error = %v", err)
	}

	if exists {
		t.Error("ExistsByEmail() вернул true для несуществующего пользователя")
	}

	// Создаем и сохраняем пользователя
	user, err := domain.NewUser("exists@example.com", "password123", "Пользователь для проверки существования")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя: %v", err)
	}

	err = repo.Save(user)
	if err != nil {
		t.Fatalf("Не удалось сохранить пользователя: %v", err)
	}

	// Проверяем существующего пользователя
	exists, err = repo.ExistsByEmail("exists@example.com")
	if err != nil {
		t.Errorf("ExistsByEmail() error = %v", err)
	}

	if !exists {
		t.Error("ExistsByEmail() вернул false для существующего пользователя")
	}
}
