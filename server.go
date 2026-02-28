package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/ariefsn/cadel/clients"
	dbGenerated "github.com/ariefsn/cadel/db/generated"
	"github.com/ariefsn/cadel/graph"
	"github.com/ariefsn/cadel/graph/resolvers"
	authDomain "github.com/ariefsn/cadel/internal/auth"
	emailDomain "github.com/ariefsn/cadel/internal/email"
	userDomain "github.com/ariefsn/cadel/internal/user"
	"github.com/ariefsn/cadel/pkg/env"
	"github.com/ariefsn/cadel/pkg/templates"
	"github.com/vektah/gqlparser/v2/ast"
	_ "modernc.org/sqlite"
)

const defaultPort = "8080"

func init() {
	env.InitEnv()
}

func main() {
	appEnv := env.GetEnv()

	port := appEnv.App.Port
	if port == "" {
		port = defaultPort
	}

	tmplManager, err := templates.New(appEnv.TemplatesDir)
	if err != nil {
		log.Fatalf("failed to load templates: %v", err)
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./cadel.db"
	}
	sqliteDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer sqliteDB.Close()

	queries := dbGenerated.New(sqliteDB)
	authRepo := authDomain.NewAuthRepository(queries)
	userRepo := userDomain.NewUserRepository(queries)
	authService := authDomain.NewAuthService(authRepo, userRepo)

	apiClient := clients.ApiClient(appEnv)
	emailService := emailDomain.NewEmailService(apiClient, tmplManager, appEnv)

	gqlConfig := graph.Config{
		Resolvers: &resolvers.Resolver{
			AuthService:  authService,
			EmailService: emailService,
		},
	}

	srv := handler.New(graph.NewExecutableSchema(gqlConfig))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
