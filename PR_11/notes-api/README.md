# notes-api — практика № 11, REST CRUD

Учебный Go + chi сервис, handler → service → repository, in-memory карта с RWMutex. JWT, БД и Docker не нужны. По документу дисциплина: «Стартап в информационных технологиях»; это значение сохранено в отчёте.

## Запуск
Нужны актуальный стабильный Go, Git, curl.exe/PowerShell или Postman.
```powershell
go get github.com/go-chi/chi/v5@latest
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/api
```
Адрес 127.0.0.1:8080. Для другого: $env:APP_ADDR='127.0.0.1:8081' в окне запуска. Сервер останавливается Ctrl+C. При каждом новом процессе хранилище пустое, ID снова начинаются с 1. Не используйте реальные/важные данные: нет persistence и авторизации, не публикуйте стенд в Интернет.

## Контракт
GET/POST /api/v1/notes; GET/PATCH/DELETE /api/v1/notes/{id}; GET /health. Документация: api/openapi.yaml. PUT не реализован (в задании PATCH/PUT — альтернативы). POST — 201 и Location; GET/PATCH — 200; DELETE — 204 без тела. Невалидный JSON/id/title/пустой PATCH — 400; отсутствующая запись — 404; метод — 405; тело >1MiB — 413; Content-Type не application/json — 415.
Title: TrimSpace, 1..200 Unicode-кодовых точек. Content может быть пустым. Id/время задаёт сервер, лишние поля запроса запрещены. PATCH content="" очищает текст; null считается отсутствием поля, {} и null вместо объекта отклоняются. Новая заметка не содержит updatedAt; после PATCH поле появляется. CreatedAt UTC не меняется, UpdatedAt обновляется даже при повторной передаче тех же полей. Заголовки не уникальны; повтор POST создаёт новую запись. Список [] при пустом хранилище, сортировка по id ASC. Пагинация/поиск не реализованы.

## Проверки и сборка
requests.md — команды, samples — тела UTF-8, scripts/check-api.ps1 — сценарий с автоматической подстановкой ID. Тесты не требуют сети или БД; HTTP-интеграция работает через httptest, репозиторий проверяет конкурентное создание и защиту от изменения указателя UpdatedAt извне.
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\notes-api.exe ./cmd/api
.\bin\notes-api.exe
```
Перед EXE остановите go run. Race detector опционален: go test -race ./... требует поддерживаемую платформу и C-инструментарий, на Windows может потребоваться GCC/MinGW-w64 и CGO_ENABLED=1. Без него обычные go test всё равно выполняются, но не являются race-detector проверкой.

## Статус подготовки
Go в среде генерации не установлен, поэтому компиляция/тесты здесь не запускались. Исходный go.mod минимален: go get формирует require и go.sum; оба включите в Git. YAML-контракт разобран при подготовке, но фактическую совместимость HTTP подтвердите тестами.
