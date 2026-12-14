# Bookshelf API

A REST API for managing books, built in Go while learning backend engineering.

## Run
```bash
go run .
```
The server starts on http://localhost:8080

## Test
```bash
./test.sh
```

## Endpoints
| Method | Path | Description |
|---|---|---|
| GET | /books | List books (filter: `?author=`) |
| POST | /books | Create a book (supports `Idempotency-Key`) |
| GET | /books/{id} | Get one book |
| PATCH | /books/{id} | Update title and/or author |
| DELETE | /books/{id} | Delete a book |