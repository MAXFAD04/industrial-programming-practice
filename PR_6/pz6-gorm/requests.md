# Запросы для практики № 6

Сервер запущен в первом окне; эти команды — из корня проекта во втором PowerShell. JSON-файлы samples сохранены в UTF-8 без BOM.
```powershell
curl.exe -i http://localhost:8080/health
curl.exe -i -X POST http://localhost:8080/users -H "Content-Type: application/json" --data-binary "@samples/user.json"
```
Из ответа возьмите id пользователя и замените userId в samples/note.json и samples/note-second.json. Не предполагайте, что ID всегда равен 1. Затем:
```powershell
curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@samples/note.json"
curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@samples/note-second.json"
```
Возьмите ID заметки из ответа и подставьте вместо 1:
```powershell
curl.exe -i http://localhost:8080/notes/1
```
Две заметки одного автора доказывают 1:N; общий тег go у двух заметок и несколько тегов у каждой демонстрируют M:N. GET должен содержать user и tags. Тег go хранится один раз, а note_tags содержит две связи с ним.
Отрицательные проверки:
```powershell
curl.exe -i -X POST http://localhost:8080/users -H "Content-Type: application/json" --data-binary "@samples/user.json"
curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@samples/empty.json"
curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@samples/missing-user.json"
curl.exe -i http://localhost:8080/notes/abc
curl.exe -i http://localhost:8080/notes/9223372036854775807
```
Ожидается: повторный email — 409; пустой запрос — 400; отсутствующий автор — 404; некорректный ID — 400; отсутствующая заметка — 404. Большие ID выбраны как маловероятные для учебной БД; если такая запись реально существует, выберите другой отсутствующий ID.
Автоматический позитивный сценарий без ручной подстановки ID:
```powershell
.\scripts\check-api.ps1
```
Он создаёт уникальный email и две заметки; при повторе добавляет данные, не очищает таблицы.
