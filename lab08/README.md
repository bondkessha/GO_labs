# Лабораторная 8
1. REST CRUD: `go run ./lab08/server`.
2. SQLite хранит данные в users.db; пакет api использует параметризованные SQL-запросы через CGO.
3. Ошибки возвращаются в JSON; имя непустое, возраст 0–150.
4. Фильтры name, age, limit (1–100), offset (от 0).
5. `go test -v ./lab08/api` — тесты маршрутов и ошибок на базе в памяти.
6. Документация API (примеры curl):

```sh
curl -X POST -H 'Content-Type: application/json' -d '{"name":"Anna","age":20}' localhost:8082/users
curl localhost:8082/users
curl localhost:8082/users/1
curl -X PUT -H 'Content-Type: application/json' -d '{"name":"Bob","age":21}' localhost:8082/users/1
curl 'localhost:8082/users?name=Bob&age=21&limit=10&offset=0'
curl -X DELETE localhost:8082/users/1
```
POST возвращает 201, остальные успешные операции 200; ошибки 400, 404, 405, 500. ID в примерах замените на полученный при создании.
