package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"desafio_clean_architecture/internal/infra/postgres"
	"desafio_clean_architecture/internal/transport/graphql"
	grpcTransport "desafio_clean_architecture/internal/transport/grpc"
	"desafio_clean_architecture/internal/transport/rest"
	"desafio_clean_architecture/internal/usecase"
	pb "desafio_clean_architecture/proto"

	"github.com/graphql-go/handler"
	_ "github.com/lib/pq"
	grpcpkg "google.golang.org/grpc"
)

//go:embed migrations/001_create_orders.sql
var createOrdersMigration string

const (
	defaultHTTPPort   = "8080"
	defaultGRPCPort   = "50051"
	defaultDBHost     = "db"
	defaultDBPort     = "5432"
	defaultDBUser     = "postgres"
	defaultDBPassword = "postgres"
	defaultDBName     = "ordersdb"
)

func main() {
	httpPort := getEnv("HTTP_PORT", defaultHTTPPort)
	grpcPort := getEnv("GRPC_PORT", defaultGRPCPort)
	dbHost := getEnv("DB_HOST", defaultDBHost)
	dbPort := getEnv("DB_PORT", defaultDBPort)
	dbUser := getEnv("DB_USER", defaultDBUser)
	dbPassword := getEnv("DB_PASSWORD", defaultDBPassword)
	dbName := getEnv("DB_NAME", defaultDBName)

	db := waitForDB(fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbPort, dbUser, dbPassword, dbName))
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	repo := postgres.NewOrderRepository(db)
	useCase := usecase.NewOrderUseCase(repo)

	http.HandleFunc("/order", rest.NewOrderHandler(useCase).ServeHTTP)

	schema := graphql.NewSchema(useCase)
	graphqlHandler := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})
	http.Handle("/graphql", graphqlHandler)

	go startHTTPServer(httpPort)
	startGRPCServer(grpcPort, useCase)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func waitForDB(dsn string) *sql.DB {
	var db *sql.DB
	var err error
	for i := 0; i < 20; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			return db
		}
		log.Printf("waiting for db: %v", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("could not connect to db after retries: %v", err)
	return nil
}

func runMigrations(db *sql.DB) error {
	_, err := db.Exec(createOrdersMigration)
	return err
}

func startHTTPServer(port string) {
	addr := fmt.Sprintf(":%s", port)
	log.Printf("HTTP/GraphQL server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("http server failed: %v", err)
	}
}

func startGRPCServer(port string, useCase *usecase.OrderUseCase) {
	addr := fmt.Sprintf(":%s", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("grpc listener failed: %v", err)
	}
	server := grpcpkg.NewServer()
	pb.RegisterOrderServiceServer(server, grpcTransport.NewOrderServiceServer(useCase))
	log.Printf("gRPC server listening on %s", addr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("grpc server failed: %v", err)
	}
}
