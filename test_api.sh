#!/bin/bash

# Скрипт для тестирования API сервиса регистрации пользователей

BASE_URL="http://localhost:8080"

echo "🧪 Тестирование сервиса регистрации пользователей"
echo "=================================================="

# Проверка здоровья сервиса
echo "1. Проверка здоровья сервиса..."
curl -s -X GET "$BASE_URL/health" | jq '.' 2>/dev/null || curl -s -X GET "$BASE_URL/health"
echo -e "\n"

# Регистрация первого пользователя
echo "2. Регистрация первого пользователя..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ivan@example.com",
    "password": "password123",
    "name": "Иван Иванов"
  }' | jq '.' 2>/dev/null || curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "ivan@example.com", "password": "password123", "name": "Иван Иванов"}'
echo -e "\n"

# Попытка регистрации пользователя с тем же email
echo "3. Попытка регистрации пользователя с тем же email..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ivan@example.com",
    "password": "password456",
    "name": "Иван Петров"
  }' | jq '.' 2>/dev/null || curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "ivan@example.com", "password": "password456", "name": "Иван Петров"}'
echo -e "\n"

# Регистрация второго пользователя
echo "4. Регистрация второго пользователя..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "maria@example.com",
    "password": "securepass123",
    "name": "Мария Сидорова"
  }' | jq '.' 2>/dev/null || curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "maria@example.com", "password": "securepass123", "name": "Мария Сидорова"}'
echo -e "\n"

# Тест с неверными данными (короткий пароль)
echo "5. Тест с неверными данными (короткий пароль)..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "123",
    "name": "Тестовый пользователь"
  }' | jq '.' 2>/dev/null || curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "123", "name": "Тестовый пользователь"}'
echo -e "\n"

# Тест с неверным email
echo "6. Тест с неверным email..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "invalid-email",
    "password": "password123",
    "name": "Пользователь с неверным email"
  }' | jq '.' 2>/dev/null || curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "invalid-email", "password": "password123", "name": "Пользователь с неверным email"}'
echo -e "\n"

echo "✅ Тестирование завершено!"
