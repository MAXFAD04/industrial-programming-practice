# pz3-http — HTTP-сервер на net/http

Учебный сервис задач без сторонних библиотек и базы данных. Нужны Go >= 1.22, Git, Windows PowerShell и curl.exe. Использованы паттерны маршрутизации с HTTP-методом из Go 1.27.4. GODEBUG=httpmuxgo121=1 включать нельзя.

## Быстрый старт из папки с go.mod

```powershell
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/server
```

go.mod уже включён: go mod init не нужен. go.sum отсутствует, поскольку нет внешних модулей. Запросы и ожидаемые ответы — в requests.md; выполнять из корня проекта. JSON-файлы — в samples/.

## Маршруты

- GET /health — 200, status=ok.
- GET /tasks — 200, массив задач (пустой: []), фильтр ?q= без учёта регистра.
- POST /tasks — application/json с title, 201 и Location.
- GET /tasks/{id} — 200 либо 400/404.
- PATCH /tasks/{id} — JSON {"done":true} или {"done":false}, 200.
- DELETE /tasks/{id} — 204 без тела или 404.
- OPTIONS — демонстрационный CORS, 204.

Обязательная валидация: пустой title — 400. Дополнительная: непустой title вне 3..140 Unicode-кодовых точек после TrimSpace — 422. Визуальный символ с комбинируемыми знаками может состоять из нескольких кодовых точек. Тело JSON ограничено 1 MiB; лишние поля, null вместо объекта и второй JSON-объект отклоняются. Неверный Content-Type — 400 для соответствия методичке; charset=utf-8 принимается. Ошибки приложения — JSON error. Системные 404/405 ServeMux — стандартные текстовые ответы; GET-паттерн автоматически допускает HEAD.

Хранилище защищено RWMutex, выдаёт копии, список сортируется по ID. После остановки процесса все задачи теряются; graceful shutdown их на диск не сохраняет. ID автоинкрементный в пределах жизни процесса. Фильтр — подстрока, не морфологический поиск.

## Конфигурация, сборка, остановка

```powershell
$env:PORT="9090"
go run ./cmd/server
```

Сервер слушает :PORT на всех локальных интерфейсах. Для учебной работы не открывайте его в Интернет и не разрешайте публичные сети в брандмауэре. CORS * — демонстрация без credentials, не механизм контроля доступа.
Остановка: Ctrl+C; для воспроизводимой проверки graceful shutdown лучше собранный EXE. Приложение ловит os.Interrupt и ждёт завершения текущих запросов до 5 секунд. Закрытие окна и принудительное завершение процесса — другой сценарий.

```powershell
Remove-Item Env:PORT -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\server.exe ./cmd/server
.\bin\server.exe
```

В другом окне выполните запросы из requests.md. Нельзя одновременно занимать один порт go run и EXE.

## Домашнее задание: PowerShell-скрипт

```powershell
.\scripts\tasks.ps1 test
.\scripts\tasks.ps1 build
.\scripts\tasks.ps1 run
```

Если выполнение локального проверенного скрипта запрещено политикой, можно вызвать отдельный процесс: powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\tasks.ps1 test. Это не меняет политику системы; корпоративная политика может всё равно запретить запуск. Альтернатива — выполнить go-команды вручную, не меняя настройки безопасности.

## Состав

cmd/server — конфигурация и жизненный цикл; internal/api — маршруты, обработчики, JSON и middleware; internal/storage — синхронизированное хранилище; scripts — run/build/test; samples и requests.md — проверка API.
Дополнения: PATCH, DELETE, 3..140 символов, CORS, graceful shutdown, unit-тесты. Домашнее задание: PORT, PowerShell run/build/test, тесты httptest.

## Проверка подготовленного материала

Go toolchain в среде подготовки недоступен. Исходники и тесты включены, но компиляция и выполнение Go-тестов здесь не проводились. Подтвердите результат командами выше на своём компьютере.
