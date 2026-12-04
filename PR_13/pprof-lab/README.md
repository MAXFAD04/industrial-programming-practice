# Практика №13: pprof-lab

Отдельный учебный стенд по методичке №13, не замена/продолжение Notes API №11–12. Стандартная библиотека, Go >=1.22, нет внешних модулей/БД/JWT/Swagger. Сохраните прежний notes-api без изменений.

## Сборка и тесты, PowerShell
```powershell
go fmt ./...
go vet ./...
go test ./... -v
New-Item -ItemType Directory -Force -Path .\bin, .\artifacts | Out-Null
go build -o .\bin\pprof-lab.exe ./cmd/api
go build -o .\bin\load.exe ./cmd/load
```
Нагрузку запускайте готовым EXE, не go run, чтобы компиляция не искажала профиль сервера.

## Ручной таймер
В окне A:
```powershell
$env:APP_ADDR='127.0.0.1:8080'
$env:MODE='slow';$env:FIB_N='38';$env:TIMERS='1';$env:PROFILE_LOCKS='0'
$env:GOMAXPROCS='4'
.\bin\pprof-lab.exe
```
В B: curl.exe http://127.0.0.1:8080/work. Результат 39088169. Лог таймера измеряет только вычисление, не очередь/сеть/вывод лога. Затем повторите с MODE=fast и тем же FIB_N. Останавливать сервер Ctrl+C. MODE фиксируется при старте: изменение переменной без рестарта не меняет работу процесса.

## CPU и heap до/после
Для профилей перезапускайте с TIMERS=0 и PROFILE_LOCKS=0. Одинаковые Go/сборка/FIB_N/GOMAXPROCS/параллелизм. При MODE=slow в окне B:
```powershell
.\scripts\capture.ps1 -Label slow
```
Затем Ctrl+C в A, MODE=fast и запуск того же EXE; в B:
```powershell
.\scripts\capture.ps1 -Label fast
```
Label только именует файлы и НЕ переключает сервер. Скрипт выполняет нагрузку 40s при 8 клиентах, снимает CPU 30s на фоне нагрузки, ждёт её завершения, снимает heap с gc=1 и goroutine. Менять Seconds/Concurrency надо одинаково для обоих вариантов. Не снимайте два CPU-профиля одновременно. RPS в отчётах capture измерен под профилированием; для независимого RPS запустите load.exe отдельно без pprof. Ошибки load.json должны быть 0.

## Анализ
```powershell
go tool pprof -top .\bin\pprof-lab.exe .\artifacts\slow-cpu.pprof
go tool pprof -list 'Fib' .\bin\pprof-lab.exe .\artifacts\slow-cpu.pprof
go tool pprof -http=127.0.0.1:9999 .\bin\pprof-lab.exe .\artifacts\slow-cpu.pprof
go tool pprof -top -sample_index=inuse_space .\bin\pprof-lab.exe .\artifacts\slow-heap.pprof
go tool pprof -top -sample_index=alloc_space .\bin\pprof-lab.exe .\artifacts\slow-heap.pprof
```
Графам pprof может понадобиться Graphviz (dot -V). Список/top работают без него. Не пересобирайте и не заменяйте бинарник между съёмкой и анализом; храните соответствующий EXE с профилями при дальнейших изменениях исходников.

## Бенчмарки
```powershell
.\scripts\bench.ps1
```
Fib и FibFast сравниваются при n=30, пять повторов, -cpu=1. ns/op меньше — быстрее; B/op и allocs/op могут быть 0 у обоих. Ускорение = ns/op slow / ns/op fast. Не подставляйте туда HTTP-таймеры для n=38. При статистическом анализе можно использовать benchstat, но он не установлен/не требуется.

## Дополнительно: lock profiles
В A PROFILE_LOCKS=1 и перезапуск. /locks специально вызывает contention. Нагрузить только этот маршрут:
```powershell
.\bin\load.exe -url http://127.0.0.1:8080/locks -duration 10s -c 4
curl.exe -f -sS -o .\artifacts\block.pprof http://127.0.0.1:8080/debug/pprof/block
curl.exe -f -sS -o .\artifacts\mutex.pprof http://127.0.0.1:8080/debug/pprof/mutex
go tool pprof -top .\bin\pprof-lab.exe .\artifacts\block.pprof
go tool pprof -top .\bin\pprof-lab.exe .\artifacts\mutex.pprof
```
После демо выключите PROFILE_LOCKS. Настройки rate=1 имеют накладные расходы. /locks — искусственное упражнение, не ошибка Fib. Только включение сбора не гарантирует содержательный профиль, нужна реальная блокировка.

## Ограничения и безопасность
pprof регистрируется явно на используемом mux, а не только blank import в DefaultServeMux. Только loopback IP: APP_ADDR=0.0.0.0:8080/localhost запрещены конфигом; используйте 127.0.0.1. Профили могут раскрывать внутреннее устройство приложения, не публикуйте их и диагностический порт наружу. Длительный profile не обрывается коротким WriteTimeout. Fib(n) предназначен для неотрицательного n; HTTP конфиг ограничен 0..40 во избежание чрезмерной рекурсии/переполнения int на поддерживаемых архитектурах.
Heap показывает heap, не весь стек рекурсии/RSS. Fib сам не выделяет много heap; HTTP/fmt/runtime могут оказаться основными источниками. Не выдумывайте память/ускорение: снимите реальные измерения.

## Статус
Исходники подготовлены, но Go-компиляция/тесты/профили здесь не запускались. artifacts создаётся на вашем ПК; в ZIP нет выдуманных .pprof, результатов бенчмарков или EXE. Скрипты требуют фактической проверки в вашей Windows-среде.

## Сравнимость
Closed-loop нагрузка при одинаковых времени и параллелизме выполняет разное число запросов в slow/fast. Нельзя считать raw alloc_space памятью на запрос или выводить ускорение только из процентов CPU. Используйте benchmark B/op/allocs/op, ns/op и успешный RPS; для сопоставления HTTP-аллокаций фиксируйте число операций/нормализуйте данные.
