# pz5-db — PostgreSQL через database/sql

Требования: Windows, установленный Go (актуальная стабильная версия), PostgreSQL 14+, Git, psql. Используется pgx/v5/stdlib как драйвер database/sql. Это консольная программа, не HTTP-сервер.

## 1. База
В SQL Shell (psql) под postgres:
```sql
CREATE DATABASE todo;
\c todo
CREATE TABLE IF NOT EXISTS public.tasks (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  done BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO public.tasks (title) VALUES ('Первая задача из psql');
```
Создание БД выполняется один раз; INSERT seed при повторе добавляет новую строку. SQL-файлы включены в sql/.

## 2. Модуль и DSN
Из корня проекта:
```powershell
go get github.com/jackc/pgx/v5/stdlib@latest
go mod tidy
. .\scripts\set-db-env.ps1
```
Последняя команда запрашивает пароль скрыто, URL-кодирует его и выставляет DATABASE_URL в текущем окне. .env.example — только шаблон: .env автоматически не загружается. Пароль в коде отсутствует. sslmode=disable допустим только на локальном учебном стенде; postgres — учебная роль с избыточными правами, не конфигурация для production.
В go.mod будет записана фактическая версия pgx; её и go.sum включите в Git. Свежий pgx может потребовать Go новее 1.21: используйте актуальный стабильный Go и не понижайте версию зависимости вслепую.

## 3. Выполнение
```powershell
go fmt ./...
go vet ./...
go run .
```
Первый режим добавляет три задачи отдельно и ещё две через транзакцию; читает полный список, оба фильтра ListDone, FindByID. При каждом повторном запуске создаётся ещё пять строк. Перед CreateMany показывается промежуточный список, после — итоговый.
В psql: SELECT id, title, done, created_at FROM public.tasks ORDER BY id;
FindByID использует только что созданный ID, не жёстко заданную единицу; отсутствующий ID распознаётся errors.Is(err, sql.ErrNoRows).

## 4. Пул и измерение
Базовые настройки: maxOpen=10, maxIdle=5, lifetime=30m. Это стартовые значения для сравнения, не доказанный оптимум.
```powershell
go run . -bench -bench-out pool-results.csv
```
Эксперимент не вставляет и не удаляет задачи: выполняет SELECT 1 FROM pg_sleep($1) с 0.02 секунды, 100 запросов, 10 работников, 3 повтора для пяти профилей. CSV содержит длительность, пропускную способность, ошибки, ожидания и закрытия соединений. Статистика — приращения за измеряемый участок. Время включает открытие дополнительных соединений после Ping; это не замер полностью прогретого пула. Числа заранее не заданы. Короткий lifetime=100ms — только демонстрация переподключений, не рабочая настройка. По короткому прогону нельзя доказать оптимальность 30 минут.

## 5. Тесты
```powershell
go test ./... -v
```
Без TEST_DATABASE_URL интеграционный тест будет SKIP, а не реальная проверка БД. Подготовьте отдельную БД todo_test и такую же таблицу, затем:
```powershell
. .\scripts\set-db-env.ps1 -DbName todo_test
$env:TEST_DATABASE_URL=$env:DATABASE_URL
go test ./... -v
Remove-Item Env:TEST_DATABASE_URL -ErrorAction SilentlyContinue
. .\scripts\set-db-env.ps1 -DbName todo
```
Тест вставляет уникально помеченные строки, проверяет Create/Find/ListDone, Commit и Rollback и удаляет только свои записи. Не запускайте на production; последовательность SERIAL может получить пропуски даже после rollback. Тесты не сбрасывают таблицу.

## 6. Сборка
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz5-db.exe .
.\bin\pz5-db.exe
```
EXE тоже добавляет пять записей; DATABASE_URL должна быть задана в этом окне. После работы можно удалить переменную: Remove-Item Env:DATABASE_URL.

Статус подготовки: Go и PostgreSQL в среде генерации не запускались; работоспособность требуется подтвердить командами выше. Пароли и реальные измерения в архив не включены.
