package http

import (
	"net/http"
	"user-registration-service/internal/ports"

	"github.com/gin-gonic/gin"
)

// RegistrationHandler обрабатывает HTTP запросы для регистрации
type RegistrationHandler struct {
	registrationService ports.RegistrationServicePort
}

// NewRegistrationHandler создает новый обработчик регистрации
func NewRegistrationHandler(registrationService ports.RegistrationServicePort) *RegistrationHandler {
	return &RegistrationHandler{
		registrationService: registrationService,
	}
}

// RegisterRequest представляет запрос на регистрацию
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

// RegisterResponse представляет ответ на регистрацию
type RegisterResponse struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

// Register обрабатывает POST /register запрос
func (h *RegistrationHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверные данные запроса: " + err.Error(),
		})
		return
	}

	user, err := h.registrationService.RegisterUser(req.Email, req.Password, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := RegisterResponse{
		ID:      user.ID,
		Email:   user.Email,
		Name:    user.Name,
		Message: "Пользователь успешно зарегистрирован",
	}

	c.JSON(http.StatusCreated, response)
}
