# pz4-todo — CRUD на chi

Учебный сервис задач с хранением в памяти. Нужны Go >= 1.22, Git, PowerShell и интернет для загрузки chi.

## Подготовка
В go.mod нет строки require и go.sum не включён: их создаёт Go при загрузке зависимости. Выполните из корня:
```powershell
go get github.com/go-chi/chi/v5@latest
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
go run .
```
Версию chi не подставляем заранее: фактическую версию смотрите в go.mod после команд. Включите go.mod и go.sum в Git.

## Маршруты
GET /health; GET/POST /api/tasks; GET/PUT/DELETE /api/tasks/{id}. Дополнительно те же маршруты доступны под /api/v1/tasks. Список поддерживает done=true|false, page и limit (по умолчанию 1 и 10, максимум limit 100) и возвращает X-Total-Count.
Создание: пустой title — 400, длина после TrimSpace вне 3..100 символов — 422. PUT выполняет полную замену: нужны title и done. Данные теряются после остановки процесса; сохранение на диск не реализовано. Сервер слушает :8080 или PORT; используйте только локально. CORS * — демонстрация.
Не используется chi middleware RealIP.
