# Применение к Notes API

Скопировать overlay/ внутрь текущего notes-api. НЕ выполнять go mod init, не менять JSON-поля/URL, не устанавливать Gin/libpq рядом с уже используемыми chi/pgx.

## Предварительная база
Нужны файлы Notes API ПЗ12 и PGRepo из ПЗ14. ПЗ15 pz15-tests остаётся отдельным модулем; сюда его интерфейс UserRepo не переносится. Integration helpers используют ваши существующие:
- core.Note, core.NoteUpdate;
- service.New(storage);
- handlers.New(service);
- httpx.NewRouter(handler);
- repo.NewNoteRepoPG(pool), включая CreatePair.
Если вы сохраняли варианты ПЗ11 (PatchNote/Patch и New(storage,nil)), адаптируйте только сигнатуру PGRepo как описано в ПЗ14 и вызов service.New(storage,nil) в новом helpers_test.go. Производственные core/service для теста переименовывать не нужно.

## Зависимости и Swagger
Go get не нужен, если pgxpool/chi уже добавлены в ПЗ14. При необходимости восстановите зависимости из существующего go.mod, затем go mod tidy. Generated docs ПЗ12 должны быть реально сгенерированы; обычные тесты ПЗ12 иначе закономерно не пройдут. Не используйте этот integration-overlay для имитации generated swagger.

## Инициализация схемы
Добавленный postgres.ApplyNotesSchema(ctx,pool) содержит согласованную схему notes и created/id index. Integration использует его в собственной schema; SQL-скрипты pg_stat_statements и seed 120000 из ПЗ14 здесь НЕ запускаются. Для общего источника базовой DDL можно в main после postgres.Open добавить:
```go
if err := postgres.ApplyNotesSchema(context.Background(), pool); err != nil { return err }
```
Это опциональный вызов простого initializer, не обещание полноценного migrator. Старые данные не удаляются. В production миграции обычно запускают отдельным управляемым шагом.

## Безопасность
Не заменять DATABASE_URL основной БД на тестовый DSN в main. Тест использует только PZ16_TEST_DATABASE_URL и сам передаёт scoped-pool вашему репозиторию. ПЗ14 DATABASE_URL/POOL_MAX и тесты TEST_DATABASE_URL не используются для интеграционного стенда ПЗ16.

## Запуск
Обычные тесты: go test ./... -count=1
Интеграционные: go test -tags=integration ./integration -count=1 -parallel=4 -v
Тесты создают свои HTTP-серверы, поэтому запускать cmd/api/main.go отдельно не надо. Порт сервера назначается httptest автоматически, 8080 не используется.
