# Desafio Clean Architecture

## Execução

Use o comando único:

```bash
docker compose up --build
```

## Serviços

- REST + GraphQL: `http://localhost:8080`
- gRPC: `localhost:50051`

## Endpoints

- `GET /order` - lista pedidos
- `POST /order` - cria um pedido
- `POST /graphql` - GraphQL com a query `ListOrders`

## Observações

- O banco Postgres é provisionado pelo Docker Compose.
- A migração em `cmd/app/migrations` é aplicada automaticamente na inicialização da aplicação.
- A aplicação espera o Postgres ficar saudável antes de iniciar.
