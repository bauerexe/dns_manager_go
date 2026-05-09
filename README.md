# DNS Manager (Go)

Небольшое клиент-серверное приложение для управления DNS-серверами через файл в формате `resolv.conf`.

## Что умеет

- Добавить DNS-сервер
- Удалить DNS-сервер
- Получить список всех DNS-серверов
- Проверить health сервера (`/healthz`)

## Архитектура

- `internal/dns/manager.go` — бизнес-логика работы с DNS-записями в файле.
- `internal/dns/http.go` — HTTP API (`GET/POST/DELETE /dns`).
- `cmd/server/main.go` — запуск сервера.
- `cmd/client/main.go` — CLI-клиент для вызова API.


## Запуск сервера

```bash
go run ./cmd/server --addr :8080 --resolv /etc/resolv.conf
```

Параметры:

- `--addr` — адрес HTTP-сервера (по умолчанию `:8080`)
- `--resolv` — путь к файлу DNS-конфига (по умолчанию `/etc/resolv.conf`)

> Для работы с `/etc/resolv.conf` обычно нужны повышенные права.

## Запуск клиента

Помощь:

```bash
go run ./cmd/client --help
```

# Примеры:

```bash
# получить список
go run ./cmd/client --action list --url http://localhost:8080

# добавить DNS
go run ./cmd/client --action add --server 8.8.8.8 --url http://localhost:8080

# удалить DNS
go run ./cmd/client --action delete --server 8.8.8.8 --url http://localhost:8080
```

## HTTP API

### `GET /dns`

Ответ:

```json
{"servers": ["8.8.8.8", "1.1.1.1"]}
```

### `POST /dns`

Тело:

```json
{"server": "8.8.8.8"}
```

Коды ответа:

- `201 Created` — успешно добавлен
- `400 Bad Request` — невалидный JSON или IP
- `409 Conflict` — DNS уже существует

### `DELETE /dns`

Тело:

```json
{"server": "8.8.8.8"}
```

Коды ответа:

- `204 No Content` — успешно удалён
- `400 Bad Request` — невалидный JSON или IP
- `404 Not Found` — DNS не найден

### `GET /healthz`

- `200 OK`, тело: `ok`

## Особенности реализации

- Валидация IPv4.
- Потокобезопасная запись/чтение через `sync.Mutex`.
- Формат хранения — строки `nameserver <ip>`.

## Отладка проблем

- Сервер пишет логи в stdout (`log.LstdFlags | log.Lshortfile`).
- Для изоляции тестов используется временный файл `resolv.conf` в `t.TempDir()`.
