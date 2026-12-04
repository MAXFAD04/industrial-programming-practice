# myapp — практическая работа № 2

Учебная структура Go-проекта: cmd/myapp — вход, internal/app — сборка приложения, internal/app/handlers — HTTP-обработчики, utils — учебные общие функции. Реализованы базовое задание и упражнения A–C. Go >= 1.21, Git, PowerShell в Windows. Внешних библиотек нет; go.sum не требуется.

## Запуск из папки с go.mod
```powershell
go version
git --version
go mod tidy
go fmt ./...
go vet ./...
go test ./...
go run ./cmd/myapp
```
Сервер слушает :8081 (все локальные интерфейсы); предназначен только для учебной локальной среды. При запросе брандмауэра не включайте доступ из публичных сетей.
В другом окне:
```powershell
curl.exe -i http://localhost:8081/
curl.exe -i http://localhost:8081/ping
curl.exe -i -H "X-Request-Id: demo-123" http://localhost:8081/ping
curl.exe -i http://localhost:8081/fail
```
Ожидается: / — 200 и Hello, Go project structure!; /ping — 200 и JSON status=ok, time в UTC RFC3339; /fail — 400 и JSON error=bad_request_example. Ответы содержат X-Request-Id. Без входного ID генерируется 16 шестнадцатеричных символов. Логи: время, адрес клиента, метод, путь и ID. Неизвестный путь возвращает JSON 404. Методы отдельно не ограничиваются, как в исходной практике. /time, /echo и PORT — темы следующего занятия, сюда не включены.

## Сборка
Ctrl+C в окне сервера, затем:
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\myapp.exe ./cmd/myapp
.\bin\myapp.exe
```
Повторите запросы. Порт 8081 должен быть свободен.

## Модуль и Git
Учебное имя модуля: example.com/myapp. Менять его для локального запуска не нужно, доступ к example.com не требуется. URL Git-репозитория может отличаться. Если заменяете имя на github.com/LOGIN/myapp, замените одновременно все импорты example.com/myapp/....
go.mod уже включён: go mod init повторять не нужно. Если собираете проект вручную с нуля, сначала go mod init example.com/myapp.
.gitignore исключает bin, dist, coverage.out и логи. Сохраните исходники и go.mod в Git.

## Отступления от фрагментов методички
Обработка ошибок генерации ID и кодирования JSON; логирование один раз в middleware; ID записывается и в запрос, и в ответ; /ping вынесен в handlers; неожиданный путь возвращает 404, а не корневой текст; Run возвращает ошибку для ненулевого кода завершения. Добавлены unit-тесты httptest без запуска TCP-сервера. Учебный пакет utils оставлен по требованиям задания, хотя в реальных приложениях обычно выбирают более предметные имена.
