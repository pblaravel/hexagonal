package main

import (
	"log"
	"os"
	"user-registration-service/internal/adapters/http"
	"user-registration-service/internal/adapters/postgres"
	"user-registration-service/internal/adapters/smtp"
	"user-registration-service/internal/application"
	"user-registration-service/internal/infrastructure"

	"github.com/joho/godotenv"
)

func main() {
	// Загружаем переменные окружения
	if err := godotenv.Load("config.env"); err != nil {
		log.Println("Файл config.env не найден, используем переменные окружения")
	}

	// Подключаемся к базе данных
	db, err := infrastructure.NewPostgresConnection()
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer db.Close()

	// Инициализируем репозиторий пользователей
	userRepo := postgres.NewPostgresUserRepository(db)

	// Создаем таблицу пользователей, если она не существует
	if err := userRepo.EnsureUserTable(); err != nil {
		log.Fatal("Ошибка создания таблицы пользователей:", err)
	}

	// Инициализируем SMTP сервис
	emailService := smtp.NewSMTPEmailService()

	// Создаем сервис регистрации
	registrationService := application.NewRegistrationService(userRepo, emailService)

	// Создаем HTTP обработчик
	handler := http.NewRegistrationHandler(registrationService)

	// Настраиваем маршруты
	router := http.SetupRoutes(handler)

	// Получаем порт из переменных окружения
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Сервер запущен на порту %s", port)
	log.Fatal(router.Run(":" + port))
}
