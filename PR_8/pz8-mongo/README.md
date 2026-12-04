# pz8-mongo — MongoDB CRUD на Go

Требования: актуальный стабильный Go, Docker Desktop/Compose с Linux containers, Git, curl.exe или PowerShell. Образ mongo:7, официальный Go driver v2, chi. PostgreSQL/Redis не нужны.

## Подготовка и запуск
```powershell
.\scripts\setup-env.ps1
docker compose up -d
go get github.com/go-chi/chi/v5@latest go.mongodb.org/mongo-driver/v2@latest github.com/joho/godotenv@latest
go mod tidy
go fmt ./...
go vet ./...
go run ./cmd/api
```
setup-env создаёт .env с локальным случайным паролем, не перезаписывает существующий. Compose читает его для root MongoDB, Go — через godotenv.Load. Переменные уже заданного окружения имеют приоритет над .env. Пароли/URI не публиковать; .env исключён Git. Сервер запускается на 127.0.0.1:8080, Mongo публикуется на 127.0.0.1:27017 и хранит данные в именованном томе. Root — только учебный локальный сценарий, не production-роль приложения.

## API
POST /api/v1/notes; GET /api/v1/notes?q=&limit=&skip=; GET/PATCH/DELETE /api/v1/notes/{id}; GET /health. Заголовок title уникален, пустой/пробельный запрещён. Частичный PATCH с content="" очищает текст; {} и null не являются изменением. Поиск q — регистронезависимая буквальная подстрока, regex-метасимволы экранируются. Пустой список — []. По умолчанию limit=20, максимум 200; skip от 0 до 1000000. Невалидные числа — 400 (строже примера методички).
Дубликат title в POST и PATCH — 409; невалидный/несуществующий ObjectID — 404; неверный JSON — 400; внутренний сбой — 500, тайм-аут — 504. Unique title регистрозависим и после TrimSpace; First и first различаются. BSON/JSON: id — hex-строка, даты — ISO/RFC3339, Mongo хранит BSON Date с точностью миллисекунд.
Бонусы: GET ?cursor=1&limit=... (первый курсорный запрос, сортировка _id DESC), затем ?after=<id>&limit=..., X-Next-After в заголовке; GET /api/v1/notes/stats — count, avgContentLength в Unicode-кодовых точках через aggregation. Offset и cursor не смешиваются. TTL-индекс и $text не реализованы.

## Проверки
Запросы — requests.md, тела — samples/. Автосценарий .\scripts\check-api.ps1 создаёт уникальный title и подставляет id. Для mongosh:
```powershell
docker compose exec mongo mongosh --username root --authenticationDatabase admin --password
```
Введите пароль из локального .env в интерактивном запросе; его не нужно писать в команде. В mongosh: use pz8; show collections; db.notes.getIndexes(); db.notes.find().pretty(). Для JS-файла можно использовать load, если он предварительно скопирован в контейнер (инструкция в Word).

## Тесты и сборка
```powershell
go test ./... -v
.\scripts\test.ps1
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz8-mongo.exe ./cmd/api
```
Без TEST_MONGO_URI интеграционный тест будет SKIP. Скрипт test.ps1 читает URI из сгенерированного .env, запускает тест и восстанавливает прежнее окружение. Тест создаёт только отдельную случайную БД pz8_test_<ObjectID> и после удаляет именно её; не запускайте на production. Проверяются CRUD, unique при Create/Update, частичный PATCH, поиск, cursor и aggregation.
Остановите прежний Go перед запуском .\bin\pz8-mongo.exe. Запускайте из корня: там ищется .env. go.mod/go.sum после установки зависимостей включить в Git.

## Остановка и типовые ошибки
Ctrl+C для API; docker compose stop для Mongo. docker compose start — повторный запуск. docker compose down сохраняет именованный том; не применяйте down -v без осознанного решения удалить все учебные данные. Изменение root-пароля в .env НЕ меняет пароль уже созданного пользователя в существующем томе.
Auth error: authSource=admin, правильный пароль и нужный экземпляр. Duplicate key — 409, измените title. Port in use — измените host-порт в Compose и MONGO_URI согласованно. Ошибка подключения к 127.0.0.1 из Go-контейнера: этот проект запускает Go на Windows, не внутри контейнера.

Драйвер v2 отличается от v1 в методичке: /v2 в импортах, bson.ObjectID вместо primitive.ObjectID, mongo.Connect(options...) вместо NewClient/Connect. Не смешивайте эти API. Подготовка не включала реальную компиляцию и запуск MongoDB; подтвердите результат командами самостоятельно.
