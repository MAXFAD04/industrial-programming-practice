# Практика № 7: запросы PowerShell

Сначала запустите Redis и Go-сервер. Значения и время в ответах будут фактическими.
```powershell
curl.exe -i "http://127.0.0.1:8080/set?key=test&value=hello"
curl.exe -i "http://127.0.0.1:8080/get?key=test"
curl.exe -i "http://127.0.0.1:8080/ttl?key=test"
Start-Sleep -Seconds 11
curl.exe -i "http://127.0.0.1:8080/get?key=test"
curl.exe -i "http://127.0.0.1:8080/ttl?key=test"
```
Ожидается: SET/GET/TTL — 200; сразу после установки TTL около 10s (не строго 10); после ожидания GET — 404, TTL — 200 и -2. GET не продлевает срок жизни. Повторный SET снова задаёт 10 секунд.
```powershell
curl.exe -i "http://127.0.0.1:8080/get"
curl.exe -i "http://127.0.0.1:8080/set?key=test"
```
Ожидаются 400. Для демонстрации TTL=-1 создайте через redis-cli ключ pz7:kv:persistent без EX, затем запросите /ttl?key=persistent; пример CLI есть в инструкции.
Дополнение cache-aside:
```powershell
curl.exe -i http://127.0.0.1:8080/data
curl.exe -i http://127.0.0.1:8080/data
Start-Sleep -Seconds 11
curl.exe -i http://127.0.0.1:8080/data
```
При изначально пустом ключе pz7:demo:expensive ожидается source=backend, затем cache, после истечения — backend. elapsed_ms не фиксируется заранее. Источник — искусственная операция на 300ms, не PostgreSQL. При недоступном Redis во время работы /get возвращает 503, /data пытается источник с source=backend-bypass.
