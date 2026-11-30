# Лабораторная 10
1. `go run ./lab10/hash` — MD5, SHA-256, SHA-512 и сравнение хэша. MD5 только для демонстрации, не для защиты.
2. `go run ./lab10/aes` — AES-GCM, случайный nonce. Введите encrypt, ключ из 16/24/32 байт и текст; повторите с decrypt, тем же ключом и полученным Base64.
3. `go run ./lab10/signature -mode generate`, затем `go run ./lab10/signature -mode sign -message Hello` и `go run ./lab10/signature -mode verify -message Hello`. Передайте второй стороне public.pem, signature.bin и сообщение; изменённое сообщение не проходит проверку. Ed25519 используется для подписи, не шифрования.
4. `sh lab10/tls/certs.sh`, затем `go run ./lab10/tls -server` и в другом терминале `go run ./lab10/tls`. Обе стороны проверяют сертификаты локального CA.
5–6. `go run ./lab10/secure`. JWT HS256, роли admin (CRUD) и user (чтение), сессии с HttpOnly/SameSite cookie и CSRF-токеном для изменяющих запросов с cookie. Bearer-запросы не используют cookie. Учебный пароль demo-password; HTTP только на localhost, в production нужны HTTPS, Secure cookie и полноценное управление учётными записями.

```sh
curl -c cookies.txt -H 'Content-Type: application/json' -d '{"username":"admin","password":"demo-password"}' localhost:8084/login
curl -H 'Authorization: Bearer INVALID' localhost:8084/users
curl -H 'Authorization: Bearer TOKEN' localhost:8084/users
curl -b cookies.txt -H 'Content-Type: application/json' -d '{"name":"Anna","age":20}' localhost:8084/users
curl -b cookies.txt -H 'X-CSRF-Token: CSRF' -H 'Content-Type: application/json' -d '{"name":"Anna","age":20}' localhost:8084/users
```
Замените TOKEN и CSRF значениями из ответа login. Запрос без CSRF с cookie должен вернуть 403. Повторите вход с user и убедитесь, что POST запрещён.
