package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/ariefsn/cadel/clients"
	"github.com/ariefsn/cadel/db"
	dbGenerated "github.com/ariefsn/cadel/db/generated"
	"github.com/ariefsn/cadel/graph"
	"github.com/ariefsn/cadel/graph/directives"
	"github.com/ariefsn/cadel/graph/resolvers"
	authDomain "github.com/ariefsn/cadel/internal/auth"
	emailDomain "github.com/ariefsn/cadel/internal/email"
	siteDomain "github.com/ariefsn/cadel/internal/site"
	userDomain "github.com/ariefsn/cadel/internal/user"
	"github.com/ariefsn/cadel/pkg/constant"
	"github.com/ariefsn/cadel/pkg/env"
	"github.com/ariefsn/cadel/pkg/helper"
	"github.com/ariefsn/cadel/pkg/logger"
	"github.com/ariefsn/cadel/pkg/middlewares"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/ariefsn/cadel/pkg/templates"
	"github.com/ariefsn/cadel/pkg/validator"
	"github.com/casbin/casbin/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gorilla/websocket"
	"github.com/vektah/gqlparser/v2/ast"
	_ "modernc.org/sqlite"
)

const defaultPort = "8080"

func init() {
	env.InitEnv()
	env := env.GetEnv()
	err := logger.InitLogger(env.SentryDSN, env.Mode)
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}

	validator.InitValidator()
}

func main() {
	appEnv := env.GetEnv()

	host := appEnv.App.Host
	port := appEnv.App.Port
	if port == "" {
		port = defaultPort
	}

	tmplManager, err := templates.New("./pkg/templates")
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

	sqliteDB.SetMaxOpenConns(1)

	// Migrate database
	if err := db.Migrate(sqliteDB); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Setup Chi router
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Header().Set("content-type", "application/json")
		helper.ResponseJson(w, models.ResponseModel{
			Success: false,
			Code:    constant.ResponseStatusFail.String(),
			Message: "route not found",
		})
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(405)
		w.Header().Set("content-type", "application/json")
		helper.ResponseJson(w, models.ResponseModel{
			Success: false,
			Code:    constant.ResponseStatusFail.String(),
			Message: "method not allowed",
		})
	})

	corsOpt := cors.Options{
		AllowedOrigins: []string{},
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			"Accept",
			"Origin",
			"User-Agent",
			"Referrer",
			"Host",
			"X-Requested-With",
			"X-CSRF-Token",
			string(constant.HeaderAuthorization),
		},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		ExposedHeaders:   []string{"Content-Length", "Link"},
		Debug:            false,
	}

	corsCfg := cors.New(corsOpt)

	// r.Use(proxy.ForwardedHeaders())
	r.Use(middlewares.Inject(*appEnv))
	r.Use(corsCfg.Handler)
	r.Use(middleware.Recoverer)

	// Setup Casbin
	enforcer, err := casbin.NewEnforcer("./pkg/rbac/model.conf", "./pkg/rbac/policy.csv")
	if err != nil {
		logger.Fatal(fmt.Errorf("casbin.NewEnforcer: %s", err.Error()))
	}

	queries := dbGenerated.New(sqliteDB)
	authRepo := authDomain.NewAuthRepository(queries)
	userRepo := userDomain.NewUserRepository(queries)
	authService := authDomain.NewAuthService(authRepo, userRepo)
	userService := userDomain.NewUserService(userRepo)
	siteRepo := siteDomain.NewSiteRepository(queries)
	siteService := siteDomain.NewSiteService(siteRepo)

	apiClient := clients.ApiClient(appEnv)
	emailService := emailDomain.NewEmailService(apiClient, tmplManager, appEnv)

	gqlConfig := graph.Config{
		Resolvers: &resolvers.Resolver{
			AuthService:  authService,
			EmailService: emailService,
			UserService:  userService,
			SiteService:  siteService,
		},
	}

	// Setup Directives
	gqlConfig.Directives.Protected = directives.ProtectedWithCasbin(userRepo, enforcer)

	srv := handler.New(graph.NewExecutableSchema(gqlConfig))

	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		oc := graphql.GetOperationContext(ctx)

		operationName := oc.OperationName

		if operationName == "" {
			operationName = oc.Operation.Name
		}

		logger.Info(fmt.Sprintf("[%s]", strings.ToUpper(string(oc.Operation.Operation))), models.M{
			"operationName": operationName,
			"variables":     oc.Variables,
		})

		return next(ctx)
	})
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, *transport.InitPayload, error) {
			fmt.Println(initPayload)
			return ctx, &initPayload, nil
			// return webSocketInit(ctx, initPayload)
		},
	})

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{
		MaxUploadSize: 10 * 1024 * 1024,
	})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	r.Handle("/", playground.Handler("GraphQL playground", "/query"))
	r.Handle("/query", srv)

	walkFunc := func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		route = strings.Replace(route, "/*/", "/", -1)
		fmt.Printf("%s %s\n", method, route)
		return nil
	}

	if err := chi.Walk(r, walkFunc); err != nil {
		fmt.Printf("Logging err: %s\n", err.Error())
	}

	log.Printf("connect to http://%s:%s/ for GraphQL playground", host, port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
