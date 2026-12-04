# Проверки практики № 9 (PowerShell)

samples содержат только публичные учебные пароли, не используйте их для реальных аккаунтов. Запросы из корня проекта:
```powershell
curl.exe -i -X POST http://127.0.0.1:8080/auth/register -H "Content-Type: application/json" --data-binary "@samples/register.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/register -H "Content-Type: application/json" --data-binary "@samples/duplicate.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/login -H "Content-Type: application/json" --data-binary "@samples/login.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/login -H "Content-Type: application/json" --data-binary "@samples/wrong.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/login -H "Content-Type: application/json" --data-binary "@samples/unknown.json"
```
Ожидается 201, 409, 200, 401, 401; тела последних двух одинаковы: {"error":"invalid_credentials"}. Если user@example.com уже существовал, начальная регистрация тоже 409. Для чистого сценария измените email согласованно в первых четырёх файлах либо используйте scripts/check-api.ps1 с уникальным email.
Валидация — 400:
```powershell
curl.exe -i -X POST http://127.0.0.1:8080/auth/register -H "Content-Type: application/json" --data-binary "@samples/short.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/register -H "Content-Type: application/json" --data-binary "@samples/bad-email.json"
curl.exe -i -X POST http://127.0.0.1:8080/auth/register -H "Content-Type: application/json" --data-binary "@samples/long.json"
```
JSON ответа не должен содержать password/passwordHash/password_hash или bcrypt-строку. Успешный login возвращает status/user, не JWT/сессию. Скриншоты делайте только с учебными значениями из samples.
