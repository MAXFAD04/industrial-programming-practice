# pz7-redis — SET/GET/TTL и кэш

Нужны актуальный стабильный Go, Git, Docker Desktop с Linux containers/WSL2. Сервер Redis обязателен отдельно от go-redis (go get его не устанавливает). Базовые маршруты сохраняют текстовые ответы методички.

## Запуск из корня
```powershell
docker compose up -d
docker compose exec -T redis redis-cli ping
go get github.com/redis/go-redis/v9@latest
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
go run ./cmd/server
```
Compose использует redis:7-alpine, localhost:6379, без пароля и без сохранения на диск — только учебный локальный кэш. Тег фиксирует ветку, не digest; запишите реальный redis-server --version и образ в отчёт. Базовые параметры Go: REDIS_ADDR=127.0.0.1:6379, REDIS_PASSWORD пуст, DB=0, HTTP PORT=8080. API привязан к 127.0.0.1, TTL фиксирован 10s.
В другом окне запросы из requests.md. Физический ключ HTTP /set?key=test: pz7:kv:test; префикс не даёт случайно перезаписать чужой test, но не является механизмом безопасности.

## Маршруты
GET /set?key=...&value=... — 200, записывает с TTL; GET /get?key=... — 200 или 404; GET /ttl?key=... — 200 и секунды/-1/-2; при ошибке Redis — 503; отсутствие параметра — 400. Значение TTL=-1: ключ без срока; -2: ключ отсутствует. Отсутствующий ключ — redis.Nil, не любой err.
GET /set изменяет данные только ради совместимости с учебным заданием. Для настоящего REST используйте POST/PUT, не GET; у учебных ответов установлен Cache-Control: no-store. Пустое value запрещено, как в методичке, хотя сам Redis пустые строки хранить умеет.
GET /data — дополнительная демонстрация cache-aside: искусственный источник задерживается на 300ms, повторное чтение идёт из Redis. Это не PostgreSQL и не доказательство ускорения реальной БД. При cache outage используется источник; защиты от stampede/инвалидации при изменениях нет.

## Тесты и EXE
Без TEST_REDIS_ADDR тест RedisIntegration будет SKIP; HTTP-тесты работают с fake Store.
```powershell
$env:TEST_REDIS_ADDR="127.0.0.1:6379"
go test ./... -v
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz7-redis.exe ./cmd/server
```
Остановите go run Ctrl+C и запустите .\bin\pz7-redis.exe. Интеграционный тест пишет только уникальные ключи pz7:test:..., не очищает Redis.

## Остановка
Остановите Go Ctrl+C, затем docker compose stop. Повторный запуск — docker compose start; после остановки Redis в этом стенде записи не сохраняются. docker compose down удаляет только созданный этим проектом контейнер/сеть; FLUSHDB/FLUSHALL не нужны.

## Зависимости и статус
Изначальный go.mod не содержит require/go.sum: они формируются go get и go mod tidy; добавьте их в Git. Современный go-redis поддерживает последние версии Go, не ориентируйтесь только на минимальную директиву исходного файла. Компиляция и фактические Go/Redis-тесты в среде подготовки не выполнялись; команды выше служат для проверки на вашем ПК.
