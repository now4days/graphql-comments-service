package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/now4days/comments-service/internal/db"
	"github.com/now4days/comments-service/internal/gql"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	if err := db.InitDB(dsn); err != nil {
		log.Fatalf("failed to init database: %v", err)
	}
	defer db.Close()

	srv := handler.NewDefaultServer(
		gql.NewExecutableSchema(
			gql.Config{Resolvers: &gql.Resolver{}},
		),
	)

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	addr := ":8080"
	log.Printf("listening on http://localhost%s/ ...", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
