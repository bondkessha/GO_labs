# Лабораторная 7
1. TCP-сервер: `go run ./lab07/server -sequential`.
2. TCP-клиент: в другом терминале `go run ./lab07/client`, введите сообщение.
3. Асинхронный сервер: `go run ./lab07/server`, запустите несколько клиентов. Ctrl+C закрывает listener и ожидает обработчики (до 10 секунд).
4. HTTP: `go run ./lab07/http`. Проверка: `curl localhost:8080/hello` и `curl -X POST -H 'Content-Type: application/json' -d '{"name":"Anna"}' localhost:8080/data`.
5. Middleware logging выводит метод, URL и длительность.
6. Чат: `go run ./lab07/chat`, откройте http://localhost:8081 в двух вкладках. Сообщения рассылаются всем. Учебная реализация WebSocket поддерживает только одиночные текстовые кадры до 65535 байт, без ping/pong и фрагментации.
