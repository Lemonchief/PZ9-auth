# ПЗ №9 — Регистрация и вход с bcrypt

Бекетов Александр Павлович, ЭФМО-01-26. Дата: 23.12.2026.

Приложение: cmd/api, internal/core, internal/repo, internal/http/handlers и internal/platform/config. PostgreSQL + GORM, таблица users создаётся через AutoMigrate. Требуется Go 1.25+ и Docker Desktop; проверено с Go 1.27.5, PostgreSQL 15.15, GORM 1.31.2.

## Запуск из PowerShell

```powershell
docker compose up -d --wait
$env:DB_DSN='postgres://postgres:postgres@localhost:5439/pz9?sslmode=disable'
$env:BCRYPT_COST='12'
$env:APP_ADDR=':8080'
go run ./cmd/api
```

.env.example — образец; значения задаются в текущем окне, автоматической загрузки .env нет.

## Запросы в другом окне

```powershell
$url='http://localhost:8080/auth'
Invoke-RestMethod ($url+'/register') -Method Post -ContentType 'application/json' -Body '{"email":"user@example.com","password":"Secret123!"}'
# 201, status=ok и user с id/email
Invoke-RestMethod ($url+'/login') -Method Post -ContentType 'application/json' -Body '{"email":"user@example.com","password":"Secret123!"}'
# 200, без токена
```

Повтор email даёт 409, неверный пароль/неизвестный email — одинаковый 401 invalid_credentials. Неверный JSON, email или длина пароля — 400. Пароль: минимум 8 символов и максимум 72 байта (ограничение bcrypt). Email приводится к нижнему регистру и обрезается по краям. JSON не содержит PasswordHash; серверные логи не содержат паролей и хэшей. Cost по умолчанию 12; BCRYPT_COST проверяется по допустимому диапазону bcrypt. Для /auth/login задано 5 попыток за 5 минут на IP, затем 429.

```powershell
docker compose exec postgres psql -U postgres -d pz9 -c '\d users'
go test -v ./...
go vet ./...
go build -o bin/app.exe ./cmd/api
```

При повторном запуске ранее зарегистрированный email остаётся в БД. Connection refused: проверить готовность контейнера и порт 5439. Ошибка DB_DSN: задать переменную в том окне, где запускается Go. После проверки контейнер можно остановить командой docker compose stop; данные остаются в томе.
