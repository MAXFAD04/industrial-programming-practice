# REST CRUD: запросы PowerShell

Сервер запущен в первом окне. Эти запросы выполняются из корня проекта во втором, чтобы находились samples. В JSON-файлах UTF-8 без BOM.
```powershell
curl.exe -i http://127.0.0.1:8080/api/v1/notes
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/create.json"
```
Из ответа возьмите реальный id и подставьте ниже:
```powershell
$id=1
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/patch.json"
curl.exe -i http://127.0.0.1:8080/api/v1/notes
```
Ожидается пустой список [] на свежем сервере, POST 201 и Location, GET/PATCH 200. После PATCH меняется content, сохраняются title/id/createdAt и появляется updatedAt.
Негативные проверки:
```powershell
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/blank-title.json"
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/unknown-field.json"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/empty.json"
curl.exe -i http://127.0.0.1:8080/api/v1/notes/abc
```
Каждый даёт 400. POST/PATCH без application/json — 415; тело свыше 1MiB — 413. Финальная проверка:
```powershell
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/$id"
```
Ожидается 204 без тела, 404 и повторный 404. Повторный DELETE не меняет итогового состояния и остаётся идемпотентным по эффекту, хотя статус отличается. Автоматический позитивный сценарий: scripts/check-api.ps1.
