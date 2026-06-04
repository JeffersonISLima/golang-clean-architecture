FROM golang:1.25-alpine AS proto-builder

RUN apk add --no-cache protobuf protobuf-dev
RUN --network=host go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

WORKDIR /app
COPY go.mod go.sum ./
RUN --network=host go mod download

COPY proto/ ./proto/
RUN mkdir -p internal/infra/grpc/pb && \
    protoc \
      --proto_path=proto \
      --go_out=internal/infra/grpc/pb \
      --go_opt=paths=source_relative \
      --go-grpc_out=internal/infra/grpc/pb \
      --go-grpc_opt=paths=source_relative \
      orders.proto

FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN --network=host go mod download

COPY --from=proto-builder /app/internal/infra/grpc/pb/ ./internal/infra/grpc/pb/
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/ordersystem

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/main .
COPY sql/migrations/ ./sql/migrations/

EXPOSE 8000 50051 8080

CMD ["./main"]
