# Практика № 10: запросы PowerShell

Сначала установите переменные окружения и запустите сервер. Демо-пароль secret123 публичный и годится только для учебного in-memory стенда. Токены в выводе не публикуйте, если используете собственные значения.
```powershell
$admin = (curl.exe -s -X POST http://127.0.0.1:8080/api/v1/login -H "Content-Type: application/json" --data-binary "@samples/login-admin.json") | ConvertFrom-Json
$user = (curl.exe -s -X POST http://127.0.0.1:8080/api/v1/login -H "Content-Type: application/json" --data-binary "@samples/login-user.json") | ConvertFrom-Json
curl.exe -i http://127.0.0.1:8080/api/v1/me -H "Authorization: Bearer $($admin.access_token)"
curl.exe -i http://127.0.0.1:8080/api/v1/admin/stats -H "Authorization: Bearer $($admin.access_token)"
curl.exe -i http://127.0.0.1:8080/api/v1/admin/stats -H "Authorization: Bearer $($user.access_token)"
```
Ожидается 200, 200, 403. Без заголовка или с некорректным токеном ответ 401 и WWW-Authenticate: Bearer.
```powershell
curl.exe -i http://127.0.0.1:8080/api/v1/users/2 -H "Authorization: Bearer $($user.access_token)"
curl.exe -i http://127.0.0.1:8080/api/v1/users/1 -H "Authorization: Bearer $($user.access_token)"
curl.exe -i http://127.0.0.1:8080/api/v1/users/1 -H "Authorization: Bearer $($admin.access_token)"
```
Ожидается 200, 403, 200. Refresh-флоу:
```powershell
$body = @{ refresh_token = $user.refresh_token } | ConvertTo-Json -Compress
$tmp = Join-Path $env:TEMP 'pz10-refresh.json'
[System.IO.File]::WriteAllText($tmp, $body, [System.Text.UTF8Encoding]::new($false))
$new = (curl.exe -s -X POST http://127.0.0.1:8080/api/v1/refresh -H "Content-Type: application/json" --data-binary "@$tmp") | ConvertFrom-Json
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/refresh -H "Content-Type: application/json" --data-binary "@$tmp"
Remove-Item $tmp -Force
```
Первый refresh возвращает новую пару, повтор старого refresh — 401, после обнаружения повторного использования новая цепочка тоже отзывается. Старый access остаётся валидным до своего exp, это ограничение stateless-проверки.
Ошибки:
```powershell
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/login -H "Content-Type: application/json" --data-binary "@samples/login-wrong.json"
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/login -H "Content-Type: application/json" --data-binary "@samples/login-unknown.json"
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/login -H "Content-Type: application/json" --data-binary "@samples/empty.json"
```
Первые два — одинаковые 401, пустой JSON — 400. Не более 5 попыток входа за 5 минут с одного peer-адреса; шестая — 429 и Retry-After. Ручной сценарий выше уже тратит пять попыток входа (два успешных и три ошибочных). Автосценарий .\scripts\check-api.ps1 делает два входа и запускается отдельно; между полными прогонами подождите пять минут либо перезапустите сервер.
