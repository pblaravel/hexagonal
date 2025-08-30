package domain

import (
	"testing"
	"time"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		nameStr  string
		wantErr  bool
	}{
		{
			name:     "успешное создание пользователя",
			email:    "test@example.com",
			password: "password123",
			nameStr:  "Тестовый пользователь",
			wantErr:  false,
		},
		{
			name:     "пустой пароль",
			email:    "test@example.com",
			password: "",
			nameStr:  "Тестовый пользователь",
			wantErr:  false, // bcrypt может обработать пустой пароль
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.email, tt.password, tt.nameStr)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if user == nil {
					t.Error("NewUser() вернул nil пользователя")
					return
				}

				// Проверяем поля пользователя
				if user.Email != tt.email {
					t.Errorf("NewUser() email = %v, want %v", user.Email, tt.email)
				}
				if user.Name != tt.nameStr {
					t.Errorf("NewUser() name = %v, want %v", user.Name, tt.nameStr)
				}
				if user.Password == tt.password {
					t.Error("NewUser() пароль не был захеширован")
				}
				if user.ID == "" {
					t.Error("NewUser() ID пустой")
				}
				if user.CreatedAt.IsZero() {
					t.Error("NewUser() CreatedAt не установлен")
				}
				if user.UpdatedAt.IsZero() {
					t.Error("NewUser() UpdatedAt не установлен")
				}
			}
		})
	}
}

func TestUser_ValidatePassword(t *testing.T) {
	// Создаем пользователя с паролем
	user, err := NewUser("test@example.com", "password123", "Тестовый пользователь")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя для теста: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{
			name:     "правильный пароль",
			password: "password123",
			want:     true,
		},
		{
			name:     "неправильный пароль",
			password: "wrongpassword",
			want:     false,
		},
		{
			name:     "пустой пароль",
			password: "",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := user.ValidatePassword(tt.password); got != tt.want {
				t.Errorf("User.ValidatePassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_Fields(t *testing.T) {
	user, err := NewUser("test@example.com", "password123", "Тестовый пользователь")
	if err != nil {
		t.Fatalf("Не удалось создать пользователя: %v", err)
	}

	// Проверяем, что все поля установлены корректно
	if user.Email != "test@example.com" {
		t.Errorf("Email = %v, want test@example.com", user.Email)
	}
	if user.Name != "Тестовый пользователь" {
		t.Errorf("Name = %v, want Тестовый пользователь", user.Name)
	}
	if user.Password == "password123" {
		t.Error("Password должен быть захеширован")
	}
	if len(user.ID) == 0 {
		t.Error("ID не должен быть пустым")
	}
	if user.CreatedAt.After(time.Now()) {
		t.Error("CreatedAt не может быть в будущем")
	}
	if user.UpdatedAt.After(time.Now()) {
		t.Error("UpdatedAt не может быть в будущем")
	}
}
