# Практика №15 — unit-тесты Go (testing + testify)

Самостоятельный модуль pz15-tests, разрешённый методичкой. Notes API ПЗ11–14 не изменяется: здесь изолированные mathx/stringsx/service, без БД, Docker, сети и переменных окружения во время целевых unit-тестов. Тестовый сервис UserRepo — отдельная учебная модель, не замена Notes API и не возврат к логину.

## Требования и установка
Go >=1.24 (b.Loop в дополнительном benchmark), PowerShell/Git. Основные unit-упражнения сами по себе не требуют B.Loop, но в этом комплекте benchmark включён. Первая установка testify требует загрузки зависимостей; это не означает, что тесты обращаются в сеть.
```powershell
go version
go get github.com/stretchr/testify@latest
go mod tidy
go fmt ./...
go vet ./...
go test ./... -count=1
```
В готовом ZIP go.mod уже есть: go mod init повторять не надо. go.sum создаётся после загрузки. Сохраните фактические go.mod/go.sum в Git. Если ваш Go старее 1.24, обновите инструмент либо сознательно замените только benchmark на совместимый вариант, учитывая риск оптимизации тривиальной Sum; не используйте B.Loop на старом Go.

## Что проверяется
- mathx: таблицы Sum, положительные/отрицательные/нули; Divide и integer truncation toward zero, sentinel ErrDivideByZero; MustDivide — отдельное бонусное panic-упражнение.
- stringsx: Clip в БАЙТАХ, max<0/0/==len/>len, обрезание и UTF-8 boundary/split. Split в середине UTF-8 разрешён контрактом учебного примера, это не unicode-safe функция.
- service: найден/не найден/иная ошибка repo; zero ID при error, ErrorIs с wrapped error, точный email и число вызовов; map stub и отдельный testify/mock с Once и AssertExpectations через t.Cleanup.

## Запуск и покрытие
```powershell
go test -v ./internal/... -count=1
go test ./internal/mathx -run '^TestDivide_OkAndError$/division_by_zero$' -v -count=1
go test -cover ./...
.\scripts\coverage.ps1 -Open
.\scripts\check.ps1
```
coverage.ps1 создаёт реальный coverage.out, coverage.html и проверяет >=70% ОТДЕЛЬНО для mathx, stringsx, service. Сводное total всех пакетов не является критерием трёх целевых пакетов; служебный cmd/covercheck не включается в порог. Проверяется statement coverage, не доля строк и не полнота всех условий. Данные не встроены в ZIP: появятся после запуска.
Если PowerShell запрещает локальный скрипт, выполните команды из него вручную или, если правила ПК допускают, запустите powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\coverage.ps1. Глобальную политику менять не требуется.

## Дополнительно: benchmark, fuzz и независимость
```powershell
go test ./internal/mathx -run '^$' -bench '^BenchmarkSum$' -benchmem -count=5
go test ./internal/stringsx -run '^$' -fuzz '^FuzzClip$' -fuzztime=10s
go test ./... -count=1 -shuffle=on
go test ./internal/... -count=10
```
Benchmark использует b.Loop (Go1.24+) и sumSink; результат тривиальной Sum чувствителен к накладным расходам/оптимизатору и не показывает скорость реального сервиса. В измерения benchmark не включайте -cover, если хотите результат без instrumentation.
FuzzClip проверяет длину, префикс и идемпотентность. Обычный go test выполняет seed-корпус, но не полноценную случайную fuzz-сессию. CI включает обычные unit-тесты, не обещает автоматически выполненный fuzz 10s.
Race detector опционален: go test -race ./... требует поддерживаемую платформу и C-инструментарий (на Windows возможен GCC/CGO). Отсутствие race-запуска не скрывайте.

## Семантика и качество
assert фиксирует провал и продолжает текущую тестовую функцию, require останавливает текущий тест/подтест через FailNow (не весь набор). Require нельзя вызывать из произвольной дочерней горутины. Тесты используют require для предпосылок, assert — для независимых результатов. Ошибки сравниваются ErrorIs, а не только текстом. Panic-тест ловит запланированную панику, поэтому зелёный panic-тест не означает, что паники не было.
Stub задаёт ответы, mock проверяет ещё и взаимодействие. Service по контракту не нормализует/валидирует email: пустая строка передаётся repo, что явно проверяется, а не выдаётся за готовую политику регистрации. Nil-repo не считается допустимой зависимостью конструктора. Переполнение int в Sum здесь отдельно не валидируется; тесты не заявляют защиту от него.
Высокое покрытие не доказывает полноту требований: важны точные ожидаемые значения, негативные кейсы и независимость. Ни один тест не использует t.Skip для обхода обязательных сценариев.

## Статус и сдача
В среде подготовки нет Go: компиляция, тесты, покрытие, fuzz, benchmark и CI не запускались. Целевые кейсы предназначены для выполнения порога, но фактический % подтвердите go test. Не публикуйте шаблон как готовый PASS/100%.
Сдайте репозиторий, README, реальные go test/cover-логи, HTML-скриншот и краткий вывод. Workflow .github/workflows/tests.yml запускает проверки и сохраняет coverage-артефакт после успешного выполнения. Generated coverage и benchmark-цифры не создаются имитацией и отсутствуют в комплекте.
