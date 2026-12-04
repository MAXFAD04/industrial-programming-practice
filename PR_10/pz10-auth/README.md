# pz10-auth — JWT, middleware, RBAC/ABAC, refresh

Учебный Go-сервис на chi и golang-jwt v5. Пользователи хранятся in-memory с bcrypt-хэшами, БД не нужна. Demo-пароль secret123 публичный; сервис не готов к публикации без HTTPS, постоянного хранилища, управления секретами и политики отзыва.

## Маршруты
POST /api/v1/login; POST /api/v1/refresh; GET /api/v1/me; GET /api/v1/users/{id}; GET /api/v1/admin/stats; GET /health. Ответы ошибок единые: {"error":"code"}. 401 — отсутствующий, неверный, просроченный токен или токен не того назначения; 403 — токен валиден, но прав недостаточно; 429 — слишком много попыток входа.

## Реализовано
HS256, access 15 минут и refresh 7 дней по умолчанию. Claims: iss, aud, sub (строка), iat, nbf, exp, jti, email, role, use; refresh содержит fid. Parser допускает только HS256, проверяет issuer, audience, exp и iat, использует 5 секунд leeway. Access-токен нельзя использовать как refresh, refresh нельзя использовать как access. AuthN кладёт typed claims в context, AuthZRoles выполняет RBAC после AuthN. ABAC: обычный user читает /users/{id} только при id == sub, admin — любой.
Refresh-ротация in-memory: старый refresh после использования больше не принимается; повторное использование отзывает всю цепочку. После обновления роль берётся из пользовательского репозитория. Access-токены не отзываются до exp: короткий TTL — компромисс stateless-модели. Blacklist теряется после перезапуска; процесс единичный, без Redis.
Из «звёздочек» выбраны единый JSON-формат ошибок и простейший rate limit входа: 5 попыток за 5 минут по прямому peer-адресу без доверия X-Forwarded-For. RS256, kid и ротация ключей не реализованы.

## Запуск
```powershell
go get github.com/go-chi/chi/v5@latest github.com/golang-jwt/jwt/v5@latest golang.org/x/crypto@latest
go mod tidy
go fmt ./...
go vet ./...
go test ./... -v
. .\scripts\set-env.ps1
go run ./cmd/server
```
set-env создаёт случайный JWT_SECRET длиной 48 байт и задаёт значения только для текущего PowerShell. Секрет не печатается и не сохраняется. После нового запуска скрипта секрет меняется: старые токены перестают проверяться. HS256 в RFC 7518 требует ключ не короче хэша, то есть минимум 256 бит; приложение требует не менее 32 байт строки. JWT_TTL поддерживается только как старый alias ACCESS_TTL; APP_PORT — alias порта на 127.0.0.1.
Запросы лежат в requests.md и samples. scripts/decode-jwt.ps1 показывает header/payload без проверки подписи — JWT не шифрует claims.

## Тесты и сборка
Тесты выполняются без сети и БД: login, generic credentials, protected routes, 401/403, forged payload, alg none, HS384, aud/iss, expired, wrong token use, refresh rotation/reuse, ABAC и 429. bcrypt cost=4 в тестах только для скорости.
```powershell
New-Item -ItemType Directory -Force -Path .\bin | Out-Null
go build -o .\bin\pz10-auth.exe ./cmd/server
.\bin\pz10-auth.exe
```
Перед запуском EXE остановите go run и задайте JWT_SECRET в том же окне. go.mod/go.sum после go get сохраните в Git. Компиляция и тесты в среде подготовки не запускались.
