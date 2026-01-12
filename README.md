# Tasks API

Простой REST API для списка задач. Хранение только в памяти, формат JSON.

## Запуск

```bash
go run ./cmd/server
```

Сервер слушает `:8080`.

## Эндпоинты

| Метод  | Путь        | Описание               | Успешный статус |
| ------ | ----------- | ---------------------- | --------------- |
| GET    | /tasks      | Получить все задачи    | 200             |
| POST   | /tasks      | Создать задачу         | 201             |
| GET    | /tasks/{id} | Получить задачу по id  | 200             |
| PUT    | /tasks/{id} | Полностью обновить     | 200             |
| DELETE | /tasks/{id} | Удалить задачу         | 204             |

Ошибки тоже в JSON:

```json
{"error":"сообщение"}
```

## Примеры

Создать задачу:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"купить молоко","done":false}'
```

Получить список:

```bash
curl -i http://localhost:8080/tasks
```

Обновить:

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"купить хлеб","done":true}'
```

Удалить:

```bash
curl -i -X DELETE http://localhost:8080/tasks/1
```

Ручные тесты: `manual-tests.md`.
