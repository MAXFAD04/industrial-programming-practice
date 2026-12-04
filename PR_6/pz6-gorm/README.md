# pz6-gorm — GORM, миграции, связи

Учебный REST на Go, chi, GORM и PostgreSQL. Нужны актуальный стабильный Go, PostgreSQL 14+, Git. Свежие зависимости могут требовать Go новее директивы 1.22 из исходного go.mod; ориентируйтесь на их требования и фактический go.mod после установки.

## Подготовка
В psql:
```sql
CREATE DATABASE pz6_gorm;
```
Таблицы вручную не создаются: AutoMigrate при старте создаёт users, notes, tags, note_tags. Используйте отдельную учебную БД, не существующую рабочую.
Из корня:
```powershell
go get gorm.io/gorm@latest gorm.io/driver/postgres@latest github.com/go-chi/chi/v5@latest
go mod tidy
. .\scripts\set-db-env.ps1
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/server
```
set-db-env задаёт DB_DSN через скрытый ввод пароля в текущем PowerShell; строка URL допустима для postgres.Open. .env.example — шаблон, автоматически не читается. Не используйте setx с паролем. sslmode=disable только для локальной практики, роль postgres не предназначена для production-приложения.

## API
GET /health — liveness 200; POST /users — 201, повтор email 409; POST /notes — 201 с user и tags; GET /notes/{id} — 200 с Preload(User, Tags). Неверный ID/тело — 400, отсутствующий автор/заметка — 404, прочая ошибка БД — 500 без исходного текста SQL клиенту. Заголовок тела: application/json; максимум 1 MiB. Имена JSON — lower camelCase: id, userId, createdAt, updatedAt. Повторные имена тегов внутри запроса удаляются; пробелы обрезаются, регистр тегов сохраняется. Email нормализуется к нижнему регистру.
Создание заметки, новых тегов и note_tags выполняется в одной транзакции. Теги переиспользуются по уникальному name с INSERT ON CONFLICT DO NOTHING. Связанные данные подгружаются Preload. Обратные ссылки Notes скрыты из JSON, чтобы не возвращать вложенные заглушки/циклы.
Сценарии — requests.md; samples — примеры; scripts/check-api.ps1 — автоматическое создание пользователя и двух заметок с общим тегом. SQL-проверки — sql/verify.sql.

## Проверка БД и тесты
SQL Shell: \c pz6_gorm, затем \dt, \d notes, \d note_tags. Показать 1:N можно SELECT по user_id либо d.Preload("Notes").First(...). M:N проверяется через note_tags.
Без TEST_DB_DSN выполняются только тесты без БД; интеграционный тест будет SKIP. Для него сначала создайте отдельную БД pz6_gorm_test:
```powershell
. .\scripts\set-db-env.ps1 -DbName pz6_gorm_test
$env:TEST_DB_DSN=$env:DB_DSN
go test ./... -v
Remove-Item Env:TEST_DB_DSN -ErrorAction SilentlyContinue
. .\scripts\set-db-env.ps1 -DbName pz6_gorm
```
Тест сам мигрирует только тестовую БД, создаёт уникальные записи и удаляет свои данные. На production не запускать.

## Сборка
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz6-gorm.exe ./cmd/server
.\bin\pz6-gorm.exe
```
Перед запуском остановите прежний процесс Ctrl+C. Порт по умолчанию 8080; можно задать $env:PORT="9090" в окне сервера. При каждом старте выполняется AutoMigrate. Данные сохраняются между запусками. Подготовка не включала реальную компиляцию и запуск БД — подтвердите командами самостоятельно. go.mod/go.sum формируются установкой зависимостей и включаются в Git.
