# Тестовые запросы — практика № 3

Запустите сервер на 8080. Команды выполняются из корня проекта во втором PowerShell. Перед первым прогоном используйте новое пустое хранилище: перезапустите сервер. Если данные уже есть, используйте ID из ответа POST вместо 1. Файлы samples включены в ZIP в UTF-8 без BOM. curl.exe читает JSON из файла — так команды не зависят от передачи вложенных кавычек разными версиями PowerShell.

## Восемь основных запросов
1. Проверка состояния — 200, {"status":"ok"}:
```powershell
curl.exe -i http://localhost:8080/health
```
2. Создание задачи — 201, id=1 при первом создании, done=false, Location: /tasks/1:
```powershell
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary "@samples/create.json"
```
3. Список — 200, JSON-массив, содержащий созданную задачу:
```powershell
curl.exe -i http://localhost:8080/tasks
```
4. Фильтр без учёта регистра — 200, задача с молоком:
```powershell
$q = [uri]::EscapeDataString('МОЛОКО')
curl.exe -i "http://localhost:8080/tasks?q=$q"
```
5. Одна задача — 200:
```powershell
curl.exe -i http://localhost:8080/tasks/1
```
6. Нет title — 400, JSON error=title is required:
```powershell
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary "@samples/empty.json"
```
7. Некорректный ID — 400, JSON error=invalid id:
```powershell
curl.exe -i http://localhost:8080/tasks/abc
```
8. Нет такой задачи — 404, JSON error=task not found:
```powershell
curl.exe -i http://localhost:8080/tasks/9999
```

## Дополнительные проверки
Короткий title — 422; некорректный JSON — 400; неправильный Content-Type — 400:
```powershell
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary "@samples/short.json"
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary "@samples/broken.json"
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: text/plain" --data-binary "@samples/create.json"
```
PATCH — 200, done=true, затем done=false:
```powershell
curl.exe -i -X PATCH http://localhost:8080/tasks/1 -H "Content-Type: application/json" --data-binary "@samples/done.json"
curl.exe -i -X PATCH http://localhost:8080/tasks/1 -H "Content-Type: application/json" --data-binary "@samples/undone.json"
```
CORS preflight — 204 и разрешающие заголовки:
```powershell
curl.exe -i -X OPTIONS http://localhost:8080/tasks/1 -H "Origin: http://localhost:3000" -H "Access-Control-Request-Method: PATCH" -H "Access-Control-Request-Headers: Content-Type"
```
DELETE — 204 без тела, затем GET — 404:
```powershell
curl.exe -i -X DELETE http://localhost:8080/tasks/1
curl.exe -i http://localhost:8080/tasks/1
```
Неподдерживаемый метод — 405 от ServeMux:
```powershell
curl.exe -i -X PUT http://localhost:8080/tasks
```
Важно: 404/405, сгенерированные самим ServeMux, могут иметь текстовое тело. Единый JSON-helper применяется к ответам обработчиков приложения. CORS-middleware демонстрационно отвечает 204 на OPTIONS любого пути, не проверяя существование маршрута.
