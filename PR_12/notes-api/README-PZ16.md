# ПЗ16 — интеграционные тесты Notes API с PostgreSQL в Docker

Overlay для существующего notes-api после ПЗ14; НЕ новый модуль и не замена каталога проекта. Распаковать overlay/ внутрь notes-api, сохранив go.mod/go.sum/ПЗ12/ПЗ14. Требования: Go, Docker Desktop с Compose v2, PowerShell. Нужны ПЗ12-совместимые router/handlers/service и ПЗ14 NoteRepoPG/pgxpool (включая CreatePair и updated_at). Методичка допускает вариант A (Docker Compose); testcontainers-go в комплект намеренно не включён.

## Что проверяется
Реальная цепочка httptest server → chi router → handlers → service → NoteRepoPG → PostgreSQL. CRUD: 201+Location+JSON, чтение и список, частичный PATCH, очистка content, 204 без тела, 404, невалидный JSON/Content-Type/ID, лишние поля, oversize, неподдерживаемый метод. Для успеха сверяются ответы и фактические строки БД. Для 400/404 проверяется, что строки не записаны/не изменены. Дополнительно: идемпотентная повторная инициализация схемы, NOT NULL SQLSTATE, rollback CreatePair на CHECK, 12 параллельных POST без потерянных записей.

## Изоляция
Compose поднимает отдельную notes-pz16-test БД notes_test_pz16 на 127.0.0.1:54321, данные в tmpfs. Каждый тест создаёт случайную schema pz16_<случайный_суффикс>, задаёт search_path КАЖДОМУ физическому соединению pgx через AfterConnect, применяет схему, использует свой HTTP-сервер и в cleanup выполняет DROP SCHEMA CASCADE. Это изолирует параллельные тесты без TRUNCATE общей таблицы. Тест отказывается работать, если база не notes_test_pz16 или хост не loopback: нельзя случайно направить его на PZ14 или рабочую БД. Не используйте DROP DATABASE/volumes прошлых работ.

## Запуск
```powershell
.\scripts\pz16\db.ps1 up
$env:PZ16_TEST_DATABASE_URL='postgres://pz16_test:local_test_only@127.0.0.1:54321/notes_test_pz16?sslmode=disable'
go test -tags=integration ./integration -count=1 -parallel=4 -v
.\scripts\pz16\db.ps1 down
```
Одной командой: .\scripts\pz16\integration.ps1 (поднимает и останавливает БД; -KeepDb оставляет её). Обычные go test ./... не включают тег integration. Явный integration-запуск без PZ16_TEST_DATABASE_URL ПАДАЕТ, а не SKIP: так нельзя принять пропуск за проверку.
Параллельные тесты используют отдельные HTTP-серверы/пулы; при параллельных тестах нужен запас max_connections PostgreSQL. Для отладки порядка/гонок: -parallel 1, -shuffle=on; -race опционален и на Windows может требовать C-инструментарий.

## Ограничения
ApplyNotesSchema — простой идемпотентный initializer, не система версионированных миграций. SQL согласован с ПЗ14 repo (updated_at nullable), поэтому не копирует пример методички с NOT NULL updated_at и триггером: иначе created_at/update semantic repo/service и ответ API изменились бы. CHECK для rollback создаётся только во временной schema теста. Лабораторные пароль/порт публичны и локальны; не используйте их для реальных систем. Pagination/filtering для основного GET /notes не тестируются, так как контракт ПЗ11–12 возвращает полный список; lab-маршруты ПЗ14 являются отдельными экспериментами.
В среде подготовки Docker/Go/PostgreSQL не запускались. Файлы проверены лишь как набор исходников; реальные результаты необходимо получить.


## Важное при применении
См. patches/PZ16-apply.md. Обычные тесты ПЗ12 требуют ранее сгенерированного docs.go; интеграционный harness не заменяет docs. Не запускайте manual db.ps1 up и автоматический integration.ps1 как два независимых параллельных окружения: они используют один тестовый compose project/порт. Для просмотра ps/logs используйте ручной вариант или -KeepDb.
После down tmpfs-данные теряются; volume прошлых практик не затрагивается. Go-скрипт не гарантирует cleanup при принудительном завершении процесса/отключении питания: compose down удалит этот одноразовый контейнер. Полный DSN не логируется кодом helper, но опубликованный учебный пароль в примерах всё равно не должен использоваться в настоящем проекте.
