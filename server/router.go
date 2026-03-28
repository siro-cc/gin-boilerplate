package server

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/siro-cc/gin-boilerplate/config"
	"github.com/siro-cc/gin-boilerplate/controllers"
	"github.com/siro-cc/gin-boilerplate/db"
	"github.com/siro-cc/gin-boilerplate/docs"
	"github.com/siro-cc/gin-boilerplate/forms"
	"github.com/siro-cc/gin-boilerplate/middleware"
	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/siro-cc/gin-boilerplate/services"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type dependencyStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// NewRouter wires the Gin engine with middleware and routes.
func NewRouter(cfg config.Config, templateGlob, staticDir string) (*gin.Engine, error) {
	switch {
	case cfg.IsProduction():
		gin.SetMode(gin.ReleaseMode)
	case cfg.IsTest():
		gin.SetMode(gin.TestMode)
	}

	binding.Validator = new(forms.DefaultValidator)

	docs.SwaggerInfo.Version = cfg.App.Version
	docs.SwaggerInfo.Host = fmt.Sprintf("localhost:%s", cfg.Server.Port)
	docs.SwaggerInfo.BasePath = "/v1"
	if cfg.Server.SSLEnabled {
		docs.SwaggerInfo.Schemes = []string{"https"}
	} else {
		docs.SwaggerInfo.Schemes = []string{"http"}
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	registerRoutes(r, cfg)

	if templateGlob != "" {
		r.LoadHTMLGlob(templateGlob)
	}

	if staticDir != "" {
		r.Static("/public", staticDir)
	}

	return r, nil
}

// NewHTTPServer builds the configured HTTP server.
func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
}

// ListenAndServe starts the HTTP server with or without TLS.
func ListenAndServe(cfg config.Config, srv *http.Server) error {
	if cfg.Server.SSLEnabled {
		return srv.ListenAndServeTLS(cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile)
	}

	return srv.ListenAndServe()
}

func registerRoutes(r *gin.Engine, cfg config.Config) {
	userRepository := models.NewUserRepository(db.GetDB())
	articleRepository := models.NewArticleRepository(db.GetDB())
	tokenManager := models.NewTokenManager(
		cfg.Auth.AccessSecret,
		cfg.Auth.RefreshSecret,
		cfg.Auth.AccessTTL,
		cfg.Auth.RefreshTTL,
	)
	authStore := models.NewAuthStore(db.GetRedis())
	authService := services.NewAuthService(tokenManager, authStore)
	userService := services.NewUserService(userRepository, authService, services.BcryptPasswordHasher{})
	profileService := services.NewProfileService(userRepository)
	articleService := services.NewArticleService(articleRepository)

	userController := controllers.NewUserController(userService, authService)
	authController := controllers.NewAuthController(authService)
	profileController := controllers.NewProfileController(profileService)
	articleController := controllers.NewArticleController(articleService)
	tokenAuth := middleware.TokenAuth(authService)

	v1 := r.Group("/v1")
	registerUserRoutes(v1, tokenAuth, userController)
	registerAuthRoutes(v1, authController)
	registerProfileRoutes(v1, tokenAuth, profileController)
	registerArticleRoutes(v1, tokenAuth, articleController)
	registerInvoiceRoutes(v1)

	r.GET("/healthz", healthHandler(cfg))
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"ginBoilerplateVersion": cfg.App.Version,
			"goVersion":             runtime.Version(),
		})
	})

	r.NoRoute(func(c *gin.Context) {
		c.HTML(http.StatusNotFound, "404.html", gin.H{})
	})
}

func healthHandler(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		statusCode := http.StatusOK
		checks := map[string]dependencyStatus{
			"database": {Status: "ok"},
			"redis":    {Status: "ok"},
		}

		if err := db.Ping(ctx); err != nil {
			statusCode = http.StatusServiceUnavailable
			checks["database"] = dependencyStatus{
				Status: "error",
				Error:  err.Error(),
			}
		}

		if err := db.PingRedis(ctx); err != nil {
			statusCode = http.StatusServiceUnavailable
			checks["redis"] = dependencyStatus{
				Status: "error",
				Error:  err.Error(),
			}
		}

		status := "ok"
		if statusCode != http.StatusOK {
			status = "degraded"
		}

		c.JSON(statusCode, gin.H{
			"status":  status,
			"version": cfg.App.Version,
			"checks":  checks,
		})
	}
}
