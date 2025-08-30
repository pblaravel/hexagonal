package http

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes настраивает маршруты для HTTP сервера
func SetupRoutes(handler *RegistrationHandler) *gin.Engine {
	router := gin.Default()

	// Добавляем middleware для CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Маршрут для регистрации пользователей
	router.POST("/register", handler.Register)

	// Маршрут для проверки здоровья сервиса
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "Сервис регистрации пользователей работает",
		})
	})

	return router
}
