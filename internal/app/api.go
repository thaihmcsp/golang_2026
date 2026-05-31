package app

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/auth"
	"github.com/thaihmcsp/golang-capstone/internal/config"
	"github.com/thaihmcsp/golang-capstone/internal/handler"
	"github.com/thaihmcsp/golang-capstone/internal/infra"
	"github.com/thaihmcsp/golang-capstone/internal/middleware"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/repository"
	"github.com/thaihmcsp/golang-capstone/internal/service"
)

type API struct{ Router *gin.Engine }

func NewAPI(cfg config.Config, logger *slog.Logger) (*API, func(), error) {
	db, err := infra.NewDatabase(cfg.DatabaseDSN)
	if err != nil {
		return nil, nil, err
	}
	redisClient, err := infra.NewRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return nil, nil, err
	}
	rabbit, err := infra.NewRabbitMQ(cfg.RabbitMQURL, logger)
	if err != nil {
		return nil, nil, err
	}

	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	tokenMaker := auth.NewTokenMaker(cfg.JWTSecret, cfg.JWTTTLMinutes)
	cacheSvc := service.NewCacheService(redisClient)
	userSvc := service.NewUserService(userRepo, tokenMaker, cfg.BcryptCost)
	teamSvc := service.NewTeamService(teamRepo, userRepo, cacheSvc, rabbit)
	assetSvc := service.NewAssetService(assetRepo, teamRepo, cacheSvc, rabbit)
	auditSvc := service.NewAuditService(auditRepo)

	userHandler := handler.NewUserHandler(userSvc, cfg.BulkImportWorkers)
	teamHandler := handler.NewTeamHandler(teamSvc)
	assetHandler := handler.NewAssetHandler(assetSvc)
	auditHandler := handler.NewAuditHandler(auditSvc)

	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(logger))
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	v1 := r.Group("/api/v1")
	v1.POST("/auth/register", userHandler.Register)
	v1.POST("/auth/login", userHandler.Login)

	protected := v1.Group("")
	protected.Use(middleware.Auth(tokenMaker, userRepo, userSvc))
	protected.POST("/auth/logout", userHandler.Logout)
	protected.GET("/users", userHandler.List)
	protected.POST("/import-users", middleware.RequireRole(models.RoleManager), userHandler.Import)

	protected.POST("/teams", middleware.RequireRole(models.RoleManager), teamHandler.Create)
	protected.GET("/teams", teamHandler.List)
	protected.POST("/teams/:id/members", middleware.RequireRole(models.RoleManager), teamHandler.AddMember)
	protected.DELETE("/teams/:id/members/:userId", middleware.RequireRole(models.RoleManager), teamHandler.RemoveMember)
	protected.POST("/teams/:id/managers", middleware.RequireRole(models.RoleManager), teamHandler.AddManager)
	protected.DELETE("/teams/:id/managers/:userId", middleware.RequireRole(models.RoleManager), teamHandler.RemoveManager)

	protected.POST("/folders", assetHandler.CreateFolder)
	protected.GET("/folders", assetHandler.ListFolders)
	protected.GET("/folders/:id", assetHandler.GetFolder)
	protected.PUT("/folders/:id", assetHandler.UpdateFolder)
	protected.DELETE("/folders/:id", assetHandler.DeleteFolder)

	protected.POST("/notes", assetHandler.CreateNote)
	protected.GET("/notes/:id", assetHandler.GetNote)
	protected.PUT("/notes/:id", assetHandler.UpdateNote)
	protected.DELETE("/notes/:id", assetHandler.DeleteNote)

	protected.POST("/shares", assetHandler.Share)
	protected.DELETE("/shares/:id", assetHandler.RevokeShare)
	protected.GET("/audit-logs", middleware.RequireRole(models.RoleManager), auditHandler.List)

	cleanup := func() {
		_ = rabbit.Close()
		_ = redisClient.Close()
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
	return &API{Router: r}, cleanup, nil
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		logger.Info("http_request", "method", c.Request.Method, "path", c.FullPath(), "status", c.Writer.Status())
	}
}
