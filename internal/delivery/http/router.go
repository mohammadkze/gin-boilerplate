package http

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_redis "github.com/go-redis/redis/v7"
)

func NewRouter(
	userHandler *UserHandler,
	articleHandler *ArticleHandler,
	authHandler *AuthHandler,
	oauthHandler *OAuthHandler,
	healthHandler *HealthHandler,
	auditHandler *AuditHandler,
	authRepo domain.AuthRepository,
	db *sqlx.DB,
	redis *_redis.Client,
	auditMiddleware *AuditMiddleware,
) *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies(nil)

	r.Use(CORS())
	r.Use(RequestID())
	r.Use(SecurityHeaders())
	r.Use(MetricsMiddleware())

	tokenAuth := TokenAuth(authRepo)

	health := r.Group("/health")
	{
		health.GET("/", healthHandler.Health)
		health.GET("/live", healthHandler.Liveness)
		health.GET("/ready", healthHandler.Readiness)
	}

	r.GET("/metrics", PrometheusHandler())

	v1 := r.Group("/v1")
	{
		v1.POST("/user/login", RateLimit(10), userHandler.Login)
		v1.POST("/user/register", RateLimit(5), userHandler.Register)
		v1.GET("/user/logout", tokenAuth, auditMiddleware.Log(), userHandler.Logout)

		v1.POST("/token/refresh", RateLimit(10), authHandler.Refresh)

		v1.POST("/article", tokenAuth, auditMiddleware.Log(), articleHandler.Create)
		v1.GET("/articles", tokenAuth, articleHandler.All)
		v1.GET("/article/:id", tokenAuth, articleHandler.One)
		v1.PUT("/article/:id", tokenAuth, auditMiddleware.Log(), articleHandler.Update)
		v1.DELETE("/article/:id", tokenAuth, auditMiddleware.Log(), articleHandler.Delete)

		if oauthHandler != nil {
			v1.GET("/oauth/login", oauthHandler.Login)
			v1.GET("/oauth/callback", oauthHandler.Callback)
		}

		admin := v1.Group("/admin")
		admin.Use(tokenAuth)
		{
			admin.GET("/audit-logs", auditHandler.Query)
			admin.POST("/audit-logs/cleanup", auditHandler.Cleanup)
		}
	}

	return r
}
