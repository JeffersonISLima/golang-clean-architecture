package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"time"

	graphql_handler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"ordersystem/configs"
	"ordersystem/internal/infra/database"
	"ordersystem/internal/infra/graph"
	"ordersystem/internal/infra/grpc/pb"
	"ordersystem/internal/infra/grpc/service"
	"ordersystem/internal/infra/web"
	"ordersystem/internal/infra/web/webserver"
	"ordersystem/internal/usecase"
)

func main() {
	cfg := configs.LoadConfig()

	db, err := openDB(cfg)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	applyMigrations(cfg)

	orderRepo := database.NewOrderRepository(db)
	createOrderUseCase := usecase.NewCreateOrderUseCase(orderRepo)
	listOrdersUseCase := usecase.NewListOrdersUseCase(orderRepo)

	go startGRPCServer(cfg, createOrderUseCase, listOrdersUseCase)
	go startGraphQLServer(cfg, createOrderUseCase, listOrdersUseCase)
	startWebServer(cfg, createOrderUseCase, listOrdersUseCase)
}

func openDB(cfg *configs.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open(cfg.DBDriver, dsn)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 30; i++ {
		if err := db.Ping(); err == nil {
			fmt.Println("Database connection established.")
			return db, nil
		}
		fmt.Printf("Waiting for database... (%d/30)\n", i+1)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("could not connect to database after 30 attempts")
}

func applyMigrations(cfg *configs.Config) {
	dsn := fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	m, err := migrate.New("file://sql/migrations", dsn)
	if err != nil {
		panic(fmt.Sprintf("migration init error: %v", err))
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		panic(fmt.Sprintf("migration error: %v", err))
	}
	fmt.Println("Migrations applied successfully.")
}

func startWebServer(cfg *configs.Config, createOrder *usecase.CreateOrderUseCase, listOrders *usecase.ListOrdersUseCase) {
	ws := webserver.NewWebServer(cfg.WebServerPort)
	handler := web.NewWebOrderHandler(createOrder, listOrders)
	ws.AddHandler("POST", "/order", handler.Create)
	ws.AddHandler("GET", "/order", handler.List)
	fmt.Printf("REST server listening on port %s\n", cfg.WebServerPort)
	ws.Start()
}

func startGRPCServer(cfg *configs.Config, createOrder *usecase.CreateOrderUseCase, listOrders *usecase.ListOrdersUseCase) {
	grpcServer := grpc.NewServer()
	orderService := service.NewOrderService(createOrder, listOrders)
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+cfg.GRPCServerPort)
	if err != nil {
		panic(fmt.Sprintf("gRPC listen error: %v", err))
	}
	fmt.Printf("gRPC server listening on port %s\n", cfg.GRPCServerPort)
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gRPC serve error: %v", err))
	}
}

func startGraphQLServer(cfg *configs.Config, createOrder *usecase.CreateOrderUseCase, listOrders *usecase.ListOrdersUseCase) {
	srv := graphql_handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			CreateOrderUseCase: createOrder,
			ListOrdersUseCase:  listOrders,
		},
	}))

	mux := http.NewServeMux()
	mux.Handle("/", playground.Handler("GraphQL playground", "/query"))
	mux.Handle("/query", srv)

	fmt.Printf("GraphQL server listening on port %s\n", cfg.GraphQLServerPort)
	if err := http.ListenAndServe(":"+cfg.GraphQLServerPort, mux); err != nil {
		panic(fmt.Sprintf("GraphQL serve error: %v", err))
	}
}
