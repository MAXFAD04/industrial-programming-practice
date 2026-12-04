# Тестовые запросы — практика № 4

Перед прогоном перезапустите сервер, чтобы хранилище было пустым. Команды выполняются из корня проекта. JSON-тела берутся из samples.

```powershell
curl.exe -i http://localhost:8080/health
curl.exe -i -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" --data-binary "@samples/create.json"
curl.exe -i http://localhost:8080/api/tasks
curl.exe -i http://localhost:8080/api/tasks/1
curl.exe -i -X PUT http://localhost:8080/api/tasks/1 -H "Content-Type: application/json" --data-binary "@samples/update.json"
curl.exe -i "http://localhost:8080/api/tasks?done=true&page=1&limit=10"
curl.exe -i http://localhost:8080/api/v1/tasks/1
curl.exe -i -X DELETE http://localhost:8080/api/tasks/1
curl.exe -i http://localhost:8080/api/tasks/1
curl.exe -i -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" --data-binary "@samples/empty.json"
curl.exe -i -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" --data-binary "@samples/short.json"
curl.exe -i http://localhost:8080/api/tasks/abc
```
Ожидается: health 200 OK; POST 201 и Location; список 200; GET/PUT 200; фильтр done=true 200 и X-Total-Count; v1 200; DELETE 204 без тела; повторный GET 404; пустой title 400; короткий title 422; abc 400. Фактические значения времени и ID сверяйте со своим запуском.
