package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/siro-cc/gin-boilerplate/config"
	"github.com/siro-cc/gin-boilerplate/db"
	"github.com/siro-cc/gin-boilerplate/server"
)

// @title           Golang Gin Boilerplate
// @version         3.0
// @description     A RESTful API boilerplate with Gin Framework, SQL database support, Redis and JWT authentication
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT License
// @license.url   https://github.com/siro-cc/gin-boilerplate/blob/master/LICENSE

// @host      localhost:9000
// @BasePath  /v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Init(cfg); err != nil {
		log.Fatal(err)
	}

	if cfg.DB.AutoMigrate {
		if err := db.EnsureSchema(); err != nil {
			_ = db.Close()
			log.Fatal(err)
		}
	}

	if err := db.InitRedis(cfg); err != nil {
		_ = db.Close()
		log.Fatal(err)
	}

	router, err := server.NewRouter(cfg, "./public/html/*", "./public")
	if err != nil {
		_ = db.Close()
		log.Fatal(err)
	}

	srv := server.NewHTTPServer(cfg, router)

	log.Printf(
		"port=%s env=%s ssl=%t version=%s cors=%v",
		cfg.Server.Port,
		cfg.App.Env,
		cfg.Server.SSLEnabled,
		cfg.App.Version,
		cfg.CORS.AllowedOrigins,
	)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe(cfg, srv)
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = db.Close()
			log.Fatal(err)
		}
		if err := db.Close(); err != nil {
			log.Printf("dependency shutdown failed: %v", err)
		}
		return
	case sig := <-signals:
		log.Printf("shutdown signal received: %s", sig)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	}

	if err := db.Close(); err != nil {
		log.Printf("dependency shutdown failed: %v", err)
	}
}
