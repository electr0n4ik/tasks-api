# Manual tests

Start server:

```bash
go run ./cmd/server
```

## GET /tasks

Success:

```bash
curl -i http://localhost:8080/tasks
```

Example response:

```http
HTTP/1.1 200 OK
Content-Type: application/json

[]
```

Error (wrong method):

```bash
curl -i -X PATCH http://localhost:8080/tasks
```

Example response:

```http
HTTP/1.1 405 Method Not Allowed
Content-Type: application/json

{"error":"method not allowed"}
```

## POST /tasks

Success:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"task one","done":false}'
```

Example response:

```http
HTTP/1.1 201 Created
Content-Type: application/json

{"id":1,"title":"task one","done":false,"created_at":"2024-01-01T00:00:00Z"}
```

Error (missing title):

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"","done":false}'
```

Example response:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json

{"error":"title is required"}
```

## GET /tasks/{id}

Success:

```bash
curl -i http://localhost:8080/tasks/1
```

Example response:

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"id":1,"title":"task one","done":false,"created_at":"2024-01-01T00:00:00Z"}
```

Error (not found):

```bash
curl -i http://localhost:8080/tasks/999
```

Example response:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json

{"error":"not found"}
```

## PUT /tasks/{id}

Success:

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"task one updated","done":true}'
```

Example response:

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"id":1,"title":"task one updated","done":true,"created_at":"2024-01-01T00:00:00Z"}
```

Error (invalid json):

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":}'
```

Example response:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json

{"error":"invalid json"}
```

## DELETE /tasks/{id}

Success:

```bash
curl -i -X DELETE http://localhost:8080/tasks/1
```

Example response:

```http
HTTP/1.1 204 No Content
Content-Type: application/json
```

Error (not found):

```bash
curl -i -X DELETE http://localhost:8080/tasks/999
```

Example response:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json

{"error":"not found"}
```
