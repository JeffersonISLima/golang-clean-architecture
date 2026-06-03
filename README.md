# Clean Architecture — Order System

Implementação do desafio **Listagem de Orders** com Clean Architecture em Go, expondo um único Use Case (`ListOrders`) através de três interfaces simultâneas: REST, gRPC e GraphQL.

## Como executar

```bash
docker compose up
```

Esse único comando:
1. Sobe o banco de dados MySQL
2. Aguarda o banco ficar saudável
3. Aplica as migrações automaticamente
4. Inicia a aplicação nas três portas

## Portas

| Serviço  | Porta | Descrição                        |
|----------|-------|----------------------------------|
| REST     | 8000  | HTTP — endpoints `/order`        |
| gRPC     | 50051 | Serviço `pb.OrderService`        |
| GraphQL  | 8080  | Endpoint `/query` + playground   |

## Endpoints

### REST

```bash
# Criar uma order
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"price": 100.50, "tax": 10.05}'

# Listar orders
curl http://localhost:8000/order
```

### GraphQL

Playground disponível em: http://localhost:8080

```graphql
# Criar uma order
mutation {
  createOrder(input: { price: 150.00, tax: 15.00 }) {
    id
    price
    tax
    finalPrice
  }
}

# Listar orders
query {
  listOrders {
    id
    price
    tax
    finalPrice
  }
}
```

### gRPC

```bash
# Criar uma order
grpcurl -plaintext \
  -d '{"price": 200.00, "tax": 20.00}' \
  localhost:50051 pb.OrderService/CreateOrder

# Listar orders
grpcurl -plaintext localhost:50051 pb.OrderService/ListOrders
```

## Arquitetura

```
cmd/ordersystem/       — entrypoint da aplicação
configs/               — carregamento de configuração via variáveis de ambiente
internal/
  domain/entity/       — entidade Order
  usecase/             — CreateOrderUseCase e ListOrdersUseCase (casos de uso)
  infra/
    database/          — implementação do repositório (MySQL)
    web/               — handler REST (chi router)
    grpc/              — serviço gRPC (protobuf)
    graph/             — resolver GraphQL (gqlgen)
proto/                 — definição do serviço gRPC (.proto)
sql/migrations/        — migrações de banco de dados
```
