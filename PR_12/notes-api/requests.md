# HTTP-проверки практики №12 (PowerShell)

После генерации и запуска:
```powershell
curl.exe -i http://127.0.0.1:8080/docs
curl.exe -i http://127.0.0.1:8080/docs/index.html
curl.exe -i http://127.0.0.1:8080/docs/doc.json
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/notes -H "Content-Type: application/json" --data-binary "@samples/create.json"
```
Ожидается 307 с Location /docs/index.html, HTML 200, JSON spec 200 и CRUD 201.
Из POST скопируйте реальный id и подставьте вместо 1:
```powershell
$id=1
curl.exe -i http://127.0.0.1:8080/api/v1/notes
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/patch.json"
curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" -H "Content-Type: application/json" --data-binary "@samples/empty.json"
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$id"
```
Ожидается 200/200/200/400/204 без тела/404. Повторите все 5 CRUD-операций через Swagger UI и сохраните фактические ответы. Генерация сама не запускает API и не очищает хранилище работающего процесса; после перезапуска Notes пуст.
