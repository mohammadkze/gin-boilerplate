package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/config"
	httpdelivery "github.com/mohammadkze/gin-boilerplate/internal/delivery/http"
	"github.com/mohammadkze/gin-boilerplate/internal/oauth"
	"github.com/mohammadkze/gin-boilerplate/internal/pkg/logger"
	"github.com/mohammadkze/gin-boilerplate/internal/repository/postgres"
	redispkg "github.com/mohammadkze/gin-boilerplate/internal/repository/redis"
	"github.com/mohammadkze/gin-boilerplate/internal/usecase"
	"github.com/mohammadkze/gin-boilerplate/db"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	logg, err := logger.New(cfg.Server.LogLevel)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logg.Sync()

	logg.Info("Starting application",
		zap.String("port", cfg.Server.Port),
		zap.String("env", cfg.Server.Env),
	)

	dbConn, err := db.NewPostgres(cfg.Database)
	if err != nil {
		logg.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer dbConn.Close()

	redisClient, err := db.NewRedis(cfg.Redis)
	if err != nil {
		logg.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	logg.Info("Connected to database and Redis")

	userRepo := postgres.NewUserRepository(dbConn)
	articleRepo := postgres.NewArticleRepository(dbConn)
	auditLogRepo := postgres.NewAuditLogRepository(dbConn)
	authRepo := redispkg.NewAuthRepository(redisClient)

	var smsProv interface{ Send(string, string) error }
	_ = smsProv

	userUC := usecase.NewUserUseCase(userRepo, authRepo, nil)
	articleUC := usecase.NewArticleUseCase(articleRepo)
	authUC := usecase.NewAuthUseCase(authRepo)
	auditLogUC := usecase.NewAuditLogUseCase(auditLogRepo)

	userHandler := httpdelivery.NewUserHandler(userUC)
	articleHandler := httpdelivery.NewArticleHandler(articleUC)
	authHandler := httpdelivery.NewAuthHandler(authUC)
	healthHandler := httpdelivery.NewHealthHandler(dbConn, redisClient)
	auditHandler := httpdelivery.NewAuditHandler(auditLogUC)
	auditMiddleware := httpdelivery.NewAuditMiddleware(auditLogUC)

	var oauthHandler *httpdelivery.OAuthHandler
	if cfg.OIDC.IssuerURL != "" {
		oidcProvider := oauth.NewOIDCProvider(
			cfg.OIDC.IssuerURL,
			cfg.OIDC.ClientID,
			cfg.OIDC.ClientSecret,
			cfg.OIDC.RedirectURL,
		)
		oauthHandler = httpdelivery.NewOAuthHandler(oidcProvider, userUC)
		logg.Info("OAuth2/OIDC provider configured")
	}

	router := httpdelivery.NewRouter(userHandler, articleHandler, authHandler, oauthHandler, healthHandler, auditHandler, authRepo, dbConn, redisClient, auditMiddleware)

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		if cfg.Server.SSL {
			if err := srv.ListenAndServeTLS(cfg.Server.SSLCertPath, cfg.Server.SSLKeyPath); err != nil && err != http.ErrServerClosed {
				logg.Fatal("Server failed", zap.Error(err))
			}
		} else {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logg.Fatal("Server failed", zap.Error(err))
			}
		}
	}()

	logg.Info("Server started", zap.String("port", cfg.Server.Port))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logg.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logg.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logg.Info("Server exited")
}
