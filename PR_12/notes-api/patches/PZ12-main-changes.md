# Точечное подключение к существующему ПЗ12

Это дополнение к notes-api, а не самостоятельный Go-модуль. Не удаляйте свой go.mod, core, service, handlers, router или docs. Базовая совместимость — последняя подготовленная версия ПЗ12: core.NoteUpdate и метод Repository.Update. Если у вас исходный ПЗ11 (core.PatchNote/Repository.Patch), сначала см. раздел совместимости в инструкции: достаточно адаптировать имя параметра/метода в новом PG-репозитории и его тесте, не переименовывать существующую архитектуру.

## cmd/api/main.go
1. Добавить импорты (существующие сохранить):
```go
"context"
"net"
"example.com/notes-api/internal/platform/postgres"
"example.com/notes-api/internal/benchapi"
```
2. После определения addr и до создания handler добавить loopback-проверку и пул. Заменить строку h:=handlers.New(service.New(repo.NewNoteRepoMem())) на:
```go
host, _, parseErr := net.SplitHostPort(addr)
if parseErr != nil { return parseErr }
ip := net.ParseIP(host)
if ip == nil || !ip.IsLoopback() {
    return errors.New("lab server must use a loopback IP such as 127.0.0.1:8080")
}
pool, err := postgres.Open(context.Background())
if err != nil { return err }
defer pool.Close()
storage := repo.NewNoteRepoPG(pool)
h := handlers.New(service.New(storage))
router := httpx.NewRouter(h)
benchapi.Mount(router, storage, pool)
```
3. В http.Server изменить только Handler: httpx.NewRouter(h) на Handler: router. Остальные таймауты, общие аннотации, проверку swag.ReadDoc, логи/запуск оставить.

Пул создаётся ОДИН раз на процесс, не в handler. Старый repo.NewNoteRepoMem остаётся для unit-тестов. Бизнес-методы Notes после этой замены используют PostgreSQL, Swagger остаётся на прежнем месте. На старте приложение проверяет Ping и не запускается с неверным DSN.

## Если основа ещё ПЗ11
Сервис тогда создавался service.New(storage,nil), а не service.New(storage). В новом файле note_pg.go замените только сигнатуру Update(... core.NoteUpdate ...) на Patch(... core.PatchNote ...); SQL внутри тот же. В интеграционном тесте аналогично замените вызов Update/тип NoteUpdate. Запуск и Mount такие же, но без требований swag.ReadDoc из ПЗ12, которых в ПЗ11 нет. Текущие core/service не переименовывайте ради адаптера.

## go.mod
Не копировать новый go.mod поверх существующего. Из корня выполнить:
```powershell
go get github.com/jackc/pgx/v5/pgxpool@latest
go mod tidy
```
Пути example.com/notes-api соответствуют ранее выданному модулю. Если ваш module иной, адаптируйте импорты во всех добавленных Go-файлах.
