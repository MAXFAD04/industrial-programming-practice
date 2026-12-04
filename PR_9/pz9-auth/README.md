# pz9-auth — регистрация/вход и bcrypt

Учебный сервис Go + chi + PostgreSQL/GORM. Не production: нет rate limit, MFA, проверки скомпрометированных паролей, JWT или сессии. HTTP только на loopback; в удалённом окружении обязателен HTTPS. PostgreSQL — отдельная БД pz9.

## Подготовка
В psql: CREATE DATABASE pz9; таблицу users создаёт AutoMigrate.
Из корня:
```powershell
go get github.com/go-chi/chi/v5@latest gorm.io/gorm@latest gorm.io/driver/postgres@latest golang.org/x/crypto/bcrypt@latest
go mod tidy
. .\scripts\set-db-env.ps1
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/api
```
Нужен актуальный стабильный Go; исходная директива go не фиксирует требования последних зависимостей. Скрипт запрашивает пароль БД скрыто и задаёт DB_DSN, BCRYPT_COST=12, APP_ADDR=127.0.0.1:8080 в текущем окне. .env.example — шаблон, .env автоматически не загружается. setx для временного секрета не используем. sslmode=disable и роль postgres — только локальная практика.

## API/политика
POST /auth/register: email валидируется и приводится к lower case/TrimSpace; пароль минимум 8 Unicode-кодовых точек и максимум 72 UTF-8 байта. Пароль не обрезается и не нормализуется. Успех 201, повтор email 409. POST /auth/login: 200 при успехе, 401 invalid_credentials и для неверного пароля, и для отсутствующего email. Ошибка БД — 500, не 401. Неверное тело — 400, тело свыше 8KiB — 413. JSON ответа — только status и public user id/email; hash скрыт также json:"-". Все ответы Cache-Control: no-store.
BcryptCost конфигурируется 10..14 в учебном приложении, по умолчанию 12; библиотека допускает более широкий диапазон. Проверка использует cost, сохранённый в хэше. Смена BCRYPT_COST влияет на новые регистрации, не выполняет автоматический rehash старых записей.
Отсутствующему пользователю делается сравнение с dummy hash, что уменьшает очевидную разницу по времени, но не гарантирует защиту от timing/enumeration. Ответ 409 на регистрации сам раскрывает занятость email по заданию.
Публичные учебные пароли samples нельзя переиспользовать. Не включайте настоящие пароли, DSN и хэши в отчёт, логи или Git.

## Проверки
requests.md — все запросы; scripts/check-api.ps1 — сценарий с уникальным email. sql/verify.sql проверяет только длину/префикс/cost хэша, не показывает полный хэш.
Тесты обработчиков используют fake UserStore. Без TEST_DB_DSN тест PostgreSQL будет SKIP. Для интеграции создайте отдельную БД pz9_test:
```powershell
. .\scripts\set-db-env.ps1 -DbName pz9_test
$env:TEST_DB_DSN=$env:DB_DSN
go test ./... -v
Remove-Item Env:TEST_DB_DSN -ErrorAction SilentlyContinue
. .\scripts\set-db-env.ps1 -DbName pz9
```
Тесты используют bcrypt cost=4 только для скорости, runtime-конфиг такого не допускает. Интеграционный тест удаляет только собственный уникальный аккаунт, не очищает таблицу.
Опционально сравнить cost без запуска БД:
```powershell
go test ./internal/http/handlers -run '^$' -bench BenchmarkHashCost -benchtime=1x -count=3
```
Это реальные локальные замеры, чисел заранее нет. bcrypt CPU-вычисление не прерывается context; context ограничивает обращения к БД, а не мгновенно останавливает хэширование.

## Сборка
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz9-auth.exe ./cmd/api
.\bin\pz9-auth.exe
```
Перед EXE остановите прежний сервер Ctrl+C. DB_DSN задаётся в том же окне. go.mod/go.sum после загрузки зависимостей включите в Git. Компиляция/запуск Go и БД в среде подготовки не выполнялись; проверьте самостоятельно.
