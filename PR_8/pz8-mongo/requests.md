# MongoDB CRUD: запросы PowerShell

Запустите Mongo и API, команды выполняйте из корня проекта. Первые POST создают уникальные title: повтор такого же title вернёт 409. Примеры samples в UTF-8.
```powershell
curl.exe -i http://127.0.0.1:8080/health
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/create.json"
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/second.json"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?limit=5&skip=0&q=first"
```
Скопируйте реальный 24-символьный id первого документа из JSON, подставьте вместо REPLACE_WITH_ID:
```powershell
$id='REPLACE_WITH_ID'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/patch.json"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/conflict.json"
```
PATCH content — 200 и неизменный title. PATCH title=Second note — 409, если второй документ существует. Другие ошибки:
```powershell
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/create.json"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/empty.json"
curl.exe -i http://127.0.0.1:8080/api/v1/notes/not-an-id
```
Ожидается 409, 400, 404 (невалидный ObjectID мапится в 404 по методичке).
Бонус: первая курсорная страница и статистика:
```powershell
$r=Invoke-WebRequest -UseBasicParsing -Uri 'http://127.0.0.1:8080/api/v1/notes?cursor=1&limit=1'
$r.Content
$after=$r.Headers['X-Next-After']
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?after=$after&limit=1"
curl.exe -i http://127.0.0.1:8080/api/v1/notes/stats
```
Удаление — последним:
```powershell
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
```
Ожидается 204 без тела, затем 404. Не используйте условный ObjectId(...) в HTTP-пути — только 24 hex-символа. Автоматический позитивный CRUD: scripts/check-api.ps1; он создаёт и затем удаляет только собственный документ.
