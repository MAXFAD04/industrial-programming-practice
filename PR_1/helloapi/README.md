# helloapi — практическое занятие № 1


## Первичная подготовка
Из папки helloapi, где расположена cmd:
```powershell
go mod init example.com/helloapi
go get github.com/google/uuid@v1.6.0
go mod tidy
go fmt ./...
go vet ./...
```
Если go.mod уже есть, не выполняйте go mod init повторно.
v1.6.0 выбрана для воспроизводимости, а не как заявление о последней версии.
go.mod и go.sum формируются командами; добавьте оба файла в Git.

## Запуск
```powershell
go run ./cmd/server
```
В другом окне PowerShell:
```powershell
curl.exe -i http://127.0.0.1:8080/hello
curl.exe -i http://127.0.0.1:8080/user
curl.exe -i http://127.0.0.1:8080/health
```
Ожидается HTTP 200. /hello: Hello, world!; /user: JSON с id (новый UUID при каждом запросе) и name=Gopher; /health: status=ok и time в RFC3339.
Остановка: Ctrl+C в окне сервера.

## Сборка
```powershell
go build -o helloapi.exe ./cmd/server
.\helloapi.exe
```
Перед запуском остановите предыдущий сервер. Повторите все HTTP-проверки.

## Конфигурация
```powershell
$env:APP_PORT="8081"
go run ./cmd/server
```
Проверяйте http://127.0.0.1:8081/hello. Переменная действует в текущем окне; после остановки удалите её:
```powershell
Remove-Item Env:APP_PORT -ErrorAction SilentlyContinue
```
По умолчанию порт 8080. Сервис привязан к 127.0.0.1 для локальной практики, а не ко всем интерфейсам.

## Структура после подготовки
```text
helloapi/
  cmd/server/main.go
  go.mod
  go.sum
  README.md
  .gitignore
```
Бонусы: APP_PORT, /health, лог метода, пути и длительности запроса. Проверка методов не добавлена: задание требует ответы на GET, а не ограничение остальных методов.

