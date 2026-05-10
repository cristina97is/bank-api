# Bank API на Go

REST API для банковского сервиса, разработанный на Go с использованием PostgreSQL, JWT-аутентификации, pgcrypto, HMAC и Docker.

Проект реализован в рамках учебного backend-проекта и демонстрирует построение многослойной архитектуры серверного приложения.


# Используемые технологии

Go 1.23+
ЗostgreSQL 17
Docker / Docker Compose
gorilla/mux
lib/pq
golang-jwt/jwt/v5
bcrypt
HMAC-SHA256
PostgreSQL pgcrypto
logrus
gomail
beevik/etree
robfig/cron

---

# Архитектура проекта

cmd/server          — точка входа приложения
internal/models     — модели данных
internal/repository — слой работы с PostgreSQL
internal/service    — бизнес-логика
internal/handler    — HTTP-обработчики
internal/router     — маршрутизация
internal/middleware — JWT middleware
internal/scheduler  — scheduler просроченных платежей
internal/config     — конфигурация
pkg/crypto          — bcrypt, HMAC, генерация карт
pkg/validator       — валидация данных
migrations          — SQL-миграции

---

# Реализованный функционал

## Пользователи

- Регистрация пользователя
- Проверка уникальности email и username
- Авторизация
- JWT-аутентификация
- Хеширование паролей через bcrypt

## Банковские счета

- Создание счетов
- Получение списка счетов пользователя
- Пополнение баланса
- Списание средств
- Переводы между счетами

## Банковские карты

- Выпуск виртуальных карт
- Генерация номера карты по алгоритму Луна
- Генерация CVV
- Генерация срока действия карты
- Хеширование CVV через bcrypt
- Шифрование номера карты через PostgreSQL pgcrypto
- Шифрование срока действия карты через pgcrypto
- Проверка целостности данных через HMAC-SHA256

## Кредиты

- Оформление кредита
- Расчёт аннуитетного платежа
- Генерация графика платежей
- Обработка просрочек
- Начисление штрафов
- Scheduler для автоматической обработки платежей

## Аналитика

- Доходы пользователя
- Расходы пользователя
- Кредитная нагрузка
- Прогноз баланса

## Интеграции

- SOAP API ЦБ РФ
- SMTP уведомления

---

# Безопасность

В проекте реализованы основные механизмы защиты данных:

- bcrypt для паролей
- bcrypt для CVV
- pgcrypto (`pgp_sym_encrypt`, `pgp_sym_decrypt`)
- HMAC-SHA256
- JWT middleware
- Проверка доступа к счетам
- Параметризованные SQL-запросы

---

# Запуск проекта

## 1. Клонировать репозиторий

git clone REPOSITORY_URL
cd bank-api-go


---

## 2. Создать `.env`

Создайте файл `.env` в корне проекта:

APP_PORT=8080

DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/bank_api?sslmode=disable

JWT_SECRET=my_jwt_secret

HMAC_SECRET=my_hmac_secret

PGP_SECRET=super_secret_key_123
PGP_SYMMETRIC_KEY=super_secret_key_123

SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=test@example.com
SMTP_PASS=password
SMTP_FROM=test@example.com

LOG_LEVEL=info

---

## 3. Установить зависимости

go mod tidy

---

## 4. Запустить PostgreSQL

docker compose up -d

Проверить контейнер:

docker ps

---

## 5. Запустить сервер

export $(grep -v '^#' .env | xargs) && go run ./cmd/server


После запуска появится сообщение:

INFO[0000] bank API started on :8080

---

# Тестирование API

## Регистрация

curl -X POST http://localhost:8080/register \
-H "Content-Type: application/json" \
-d '{"username":"testuser","email":"test@example.com","password":"Password123"}'

Пример ответа:

{
  "token": "JWT_TOKEN",
  "user_id": "USER_ID"
}


---

## Сохранить JWT

```bash
TOKEN="ВАШ_JWT_ТОКЕН"
```

---

## Создать банковский счёт

curl -X POST http://localhost:8080/accounts \
-H "Authorization: Bearer $TOKEN"

Пример ответа:

{
  "id": "ACCOUNT_ID",
  "number": "4081720260510211317",
  "currency": "RUB",
  "balance": 0
}

---

## Получить счета пользователя

curl -X GET http://localhost:8080/accounts \
-H "Authorization: Bearer $TOKEN"

---

## Пополнить баланс

curl -X POST http://localhost:8080/accounts/deposit \
-H "Authorization: Bearer $TOKEN" \
-H "Content-Type: application/json" \
-d '{"account_id":"ACCOUNT_ID","amount":10000}'

---

## Списать средства

curl -X POST http://localhost:8080/accounts/withdraw \
-H "Authorization: Bearer $TOKEN" \
-H "Content-Type: application/json" \
-d '{"account_id":"ACCOUNT_ID","amount":1000}'

---

## Выпустить карту

curl -X POST http://localhost:8080/cards \
-H "Authorization: Bearer $TOKEN" \
-H "Content-Type: application/json" \
-d '{"account_id":"ACCOUNT_ID"}'


Пример ответа:

{
  "id": "CARD_ID",
  "number": "4692647877167968",
  "expiry": "05/29",
  "number_hmac": "7375532633d60d0a9046a1f15ad4560b5d571a39da23ebe55680a5ba9b480faf",
  "expiry_hmac": "ece3fe74322d0bf2875cabacdce30a53c314e22e73dac2b15eee4340c9939aff"
}

---

## Получить карты пользователя

curl -X GET http://localhost:8080/cards \
-H "Authorization: Bearer $TOKEN"

---

## Проверка хранения карт в зашифрованном виде

Подключение к PostgreSQL:

docker exec -it bank-api-postgres psql -U postgres -d bank_api

Проверка данных:

SELECT encrypted_number, encrypted_expiry
FROM cards;

Данные должны храниться в зашифрованном виде (`BYTEA`).

---

## Перевод между счетами

curl -X POST http://localhost:8080/transfer \
-H "Authorization: Bearer $TOKEN" \
-H "Content-Type: application/json" \
-d '{
  "from_account_id":"ACCOUNT_ID_1",
  "to_account_id":"ACCOUNT_ID_2",
  "amount":500
}'


---

## Оформление кредита

curl -X POST http://localhost:8080/credits \
-H "Authorization: Bearer $TOKEN" \
-H "Content-Type: application/json" \
-d '{
  "account_id":"ACCOUNT_ID",
  "principal":50000,
  "months":12
}э

---

## Получение графика платежей


curl -X GET http://localhost:8080/credits/CREDIT_ID/schedule \
-H "Authorization: Bearer $TOKEN"


---

## Получение аналитики

curl -X GET http://localhost:8080/analytics \
-H "Authorization: Bearer $TOKEN"

---

## Прогноз баланса

curl -X GET "http://localhost:8080/accounts/ACCOUNT_ID/predict?days=30" \
-H "Authorization: Bearer $TOKEN"

---

# Основные эндпоинты

| Метод | Endpoint | Описание |
|---|---|---|
| POST | /register | Регистрация |
| POST | /login | Авторизация |
| POST | /accounts | Создать счёт |
| GET | /accounts | Получить счета |
| POST | /accounts/deposit | Пополнение |
| POST | /accounts/withdraw | Списание |
| POST | /transfer | Перевод |
| POST | /cards | Выпуск карты |
| GET | /cards | Получить карты |
| POST | /credits | Оформить кредит |
| GET | /credits/{id}/schedule | График платежей |
| GET | /analytics | Аналитика |
| GET | /accounts/{id}/predict | Прогноз |


# Остановка проекта

Остановить контейнеры:

docker compose down

Удалить данные PostgreSQL:

docker compose down -v
