# Notes API — практика №12: code-first Swagger

Полный CRUD из ПЗ11, handler → service → in-memory repository и аннотации swaggo. JWT/БД/Docker не нужны. Все данные исчезают после рестарта. Title 1..200 кодовых точек после TrimSpace, content допускает пустую строку. Список — id ASC, без пагинации/поиска/total count.

## Подготовка и запуск (PowerShell)
Из корня notes-api:
```powershell
go get github.com/go-chi/chi/v5@latest github.com/swaggo/http-swagger/v2@latest github.com/swaggo/swag@latest
.\scripts\generate-docs.ps1
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/api
```
Скрипт использует go run -mod=mod github.com/swaggo/swag/cmd/swag — версию из go.mod, отдельная глобальная установка CLI не обязательна. Для буквально приведённого в задании swag init можно установить CLI той же версии модуля. Первый запуск требует Интернет для загрузки Go-модулей. После установки JS/CSS Swagger UI поставляются http-swagger, внешняя CDN для него не нужна.
UI: http://127.0.0.1:8080/docs (307 → /docs/index.html); spec: /docs/doc.json.
APP_ADDR меняет адрес; host/schemes намеренно не заданы в аннотациях, чтобы Try it out работал с тем же origin и текущим портом. basePath=/api/v1, @Router=/notes: префикс не дублировать.

## Формат и жизненный цикл
Выбран swaggo/swag (ветка без /v2): генерация Swagger/OpenAPI 2.0, НЕ OAS3. components.schemas относится к OAS3; здесь используются definitions, body parameters, basePath. Поиск, page/limit/q и X-Total-Count не аннотированы, так как не реализованы. Swagger-комментарии не добавляют функциональность или runtime validation: это выполняет код.
Перед первым запуском генерация обязательна. docs/bootstrap.go не регистрирует фиктивную спецификацию. Реальные docs.go/swagger.json/swagger.yaml создаст swag на вашем ПК. Сервер и тест документации сообщают понятную ошибку, если генерация пропущена.
После изменения модели/маршрута/статуса: обновить код и аннотации, снова generate-docs.ps1, go mod tidy, go test ./... -v. Не править generated docs вручную. Экспорт api/swagger.yaml — точная копия результата; старый OAS3 из ПЗ11 не является вторым источником истины. cmd/checkspec проверяет 5 методов/схемы/ссылки/отсутствие ложных query-параметров/204, но не является полноценным Swagger-линтером.

## Проверка UI
POST /notes → Try it out → выполнить создание; ID взять из ответа. GET список/ID, PATCH, DELETE. Должны быть 201/200/204 и JSON-ошибки 400/404; 204 без тела. Команды curl — requests.md. Swagger не обходит бизнес-валидацию.

## Сборка
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\notes-api.exe ./cmd/api
.\bin\notes-api.exe
```
Перед EXE остановить go run. Сгенерированные docs.go регистрируют JSON внутри бинарника: docs/swagger.json не требуется рядом для работы /docs/doc.json. Экспорт для передачи другим инструментам сохраняйте в Git вместе с generated-файлами, исходниками и фактическими go.mod/go.sum.
Статус: Go/swag не запускались в среде подготовки, генерация/компиляция/тесты требуют выполнения на вашем ПК. Не заявляйте реальные результаты до проверки.

## CI
.github/workflows/docs.yml регенерирует документы и проверяет diff, включая новые неотслеживаемые generated-файлы. Перед первым push обязательно сгенерируйте и закоммитьте docs/docs.go, docs/swagger.json, docs/swagger.yaml и api/swagger.yaml. CI здесь не выполнялся. Версии генератора и модулей фиксируются фактическими go.mod/go.sum, не обновляйте их автоматически при каждом CI-прогоне.
