# Clean Architecture Challenge

## Running

Use the single command:

```bash
docker compose up --build
```

## Services

- REST + GraphQL: `http://localhost:8080`
- gRPC: `localhost:50051`

## Endpoints

- `GET /order` - list orders
- `POST /order` - create an order
- `POST /graphql` - GraphQL endpoint wth the `ListOrders` query

## Notes

- The Postgres database is provisioned by Docker Compose.
- The migration in cmd/app/migrations is applied automatically at application startup.
- The application waits for Postgres to be healthy before starting.
