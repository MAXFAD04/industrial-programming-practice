# ПЗ14 — дополнение к существующему Notes API №11–12

НЕ новый Go-проект. Распаковать содержимое overlay/ в свой notes-api, сохранив имеющиеся файлы; go mod init не выполнять. Архив не содержит go.mod/main.go, которые могли бы затереть проект. Точные изменения main: patches/PZ12-main-changes.md. По умолчанию адаптер соответствует последнему ПЗ12 (NoteUpdate/Update); совместимость с ПЗ11 (PatchNote/Patch) описана отдельно, без массовых переименований.

## Что добавлено
PostgreSQL 16 на loopback 55432, pgxpool, постоянный CRUD-репозиторий с updated_at, пробные lab-маршруты OFFSET/keyset/N запросов/batch/FTS, метрики пула, SQL schema/seed/EXPLAIN/индексы/pg_stat_statements, load-клиент RPS/p95/p99 и тесты. Прежние пять бизнес-маршрутов и Swagger сохраняются; экспериментальные /api/v1/lab/* не добавляются фиктивно в старый Swagger-контракт. Их контракт документирован здесь/в инструкции, не считать его сгенерированным.

## Быстрый запуск
```powershell
docker compose -p notes-pz14 -f compose.pz14.yaml up -d --wait
.\scripts\pz14\sql.ps1 -File sql/pz14/01_schema.sql
.\scripts\pz14\sql.ps1 -File sql/pz14/02_seed.sql
```
Seed содержит 120000 строк и требует пустую таблицу. Только отдельная учебная БД. Не загружайте его в существующие ценные данные и не применяйте docker compose down -v к чужим проектам.
```powershell
$env:DATABASE_URL='postgres://notes_lab:local_lab_only@127.0.0.1:55432/notes_lab?sslmode=disable'
$env:POOL_MAX='20'
$env:APP_ADDR='127.0.0.1:8080'
go get github.com/jackc/pgx/v5/pgxpool@latest
go mod tidy
```
После внесения main-патча и (для ПЗ12) регенерации docs:
```powershell
.\scripts\generate-docs.ps1
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
New-Item -ItemType Directory -Force -Path .\bin, .\artifacts\pz14 | Out-Null
go build -o .\bin\notes-api.exe ./cmd/api
go build -o .\bin\dbload.exe ./cmd/dbload
.\bin\notes-api.exe
```
Скрипт generate-docs относится к ранее выполненному ПЗ12, не создаётся заново этим overlay. У ПЗ11 без Swagger его нет: пропустить.

## Эксперимент
Сначала sql/pz14/03_baseline.sql, нагрузка OFFSET/many/search. Затем sql/pz14/04_indexes.sql, sql/pz14/05_optimized.sql, нагрузка OFFSET (после индекса), keyset, batch, search. Начните с малого n, одинакового для пары. Первый прогрев не считать измерением. Сравнивать одинаковую страницу, payload, число id и набор данных без параллельных записей.
```powershell
curl.exe -s 'http://127.0.0.1:8080/api/v1/lab/anchor?offset=89999'
```
Для keyset используйте createdAt/id этого ответа как after_time/after_id. Это граница для той же страницы, что OFFSET 90000. Курсор вычислять ОДИН раз вне измерения, не для каждого запроса. Пример формирования URL — в инструкции.
Перебрать POOL_MAX=2/5/10/20 при одном и том же оптимизированном запросе; сервер каждый раз перезапустить. Не считать 20 универсально лучшим числом. /debug/dbpool показывает cumulative счётчики: разность до/после важнее значения с начала процесса. Порт и debug-маршрут не публиковать.

## Тесты
Unit-тест IDs без БД. TEST_DATABASE_URL включает PGIntegration, иначе явный SKIP. Он создаёт уникальную временную schema и удаляет только её (нужен CREATE SCHEMA), не очищает notes. Перед запуском можно $env:TEST_DATABASE_URL=$env:DATABASE_URL. Unit-тесты старого in-memory Repo сохраняются. SKIP не равен проверке PostgreSQL.

## Ограничения
Старый GET /api/v1/notes по прежнему контракту возвращает все строки id ASC; не используйте его для нагрузки на 120000 записей. Lab-пагинация измеряется отдельно. Для production нужно эволюционировать основной list-контракт и аннотации, а не держать unbounded список. Лабораторные handlers вызывают методы PG-репозитория как диагностические probes, не заменяют бизнес-service CRUD.
GIN FTS — индекс выражения, не partial и не LIKE-prefix. Для pg_stat_statements настроены shared_preload_libraries и CREATE EXTENSION; PostgreSQL16 использует total_exec_time/mean_exec_time. При ошибке плана/индекса не форсировать enable_seqscan=off: исследовать данные/селективность.
Пример CreatePair демонстрирует атомарную транзакцию, но не обещает автоматического сокращения round-trip у последовательных Exec. pgx обычно использует кэш prepared statements: отдельное Prepare на каждом HTTP-запросе не нужно; выгоду надо измерить.
Redis/read-write split не реализованы. Планы/нагрузка/компиляция/CI в среде подготовки не запускались. Фактические метрики заполнить самостоятельно; в архиве нет готовых планов/профилей/EXE или выдуманных PASS.
