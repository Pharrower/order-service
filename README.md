# order-service

Микросервис заказов на Go kit: HTTP (порт 8080) и gRPC (порт 9090).

![CI](https://github.com/USERNAME/order-service/actions/workflows/ci.yml/badge.svg)

## Запуск

```bash
go run .
```

## Эндпоинты

| Метод | Путь | Описание |
|---|---|---|
| POST | `/orders` | создать заказ |
| GET | `/orders/{id}` | получить заказ |
| PATCH | `/orders/{id}/status` | сменить статус |
| GET | `/health` | проверка живости |

## Тесты

```bash
go test -race -coverprofile=coverage.out -covermode=atomic ./...
go tool cover -func=coverage.out
```
