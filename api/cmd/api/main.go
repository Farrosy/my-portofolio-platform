package main

import (
	"log"

	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/Farrosy/portfolio-platform/api/internal/config"
	apihttp "github.com/Farrosy/portfolio-platform/api/internal/delivery/http"
	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	"github.com/Farrosy/portfolio-platform/api/internal/middleware"
	apiqueue "github.com/Farrosy/portfolio-platform/api/internal/queue"
	repomysql "github.com/Farrosy/portfolio-platform/api/internal/repository/mysql"
	"github.com/Farrosy/portfolio-platform/api/internal/usecase"

	_ "github.com/Farrosy/portfolio-platform/api/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Portfolio API
// @version 1.0
// @description REST API for managing personal portfolio content (profile, CV, certificates, projects)
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()

	db, err := gorm.Open(gormmysql.Open(cfg.MySQLDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("gagal konek ke database: %v", err)
	}
	log.Println("Berhasil konek ke MySQL")

	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Profile{},
		&domain.CV{},
		&domain.Certificate{},
		&domain.Project{},
	); err != nil {
		log.Fatalf("gagal migrate: %v", err)
	}
	log.Println("AutoMigrate berhasil")

	// Wiring Project module
	projectRepo := repomysql.NewProjectRepositoryMySQL(db)
	projectUsecase := usecase.NewProjectUsecase(projectRepo)
	projectHandler := apihttp.NewProjectHandler(projectUsecase)

	// Wiring Auth module
	userRepo := repomysql.NewUserRepositoryMySQL(db)
	authUsecase := usecase.NewAuthUsecase(userRepo, cfg.JWTSecret)
	authHandler := apihttp.NewAuthHandler(authUsecase)

	// Wiring Contact module
	publisher := apiqueue.NewRedisPublisher("localhost:6379")
	contactHandler := apihttp.NewContactHandler(publisher)

	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	v1 := router.Group("/api/v1")
	{
		v1.POST("/auth/login", authHandler.Login)

		public := v1.Group("/public")
		{
			public.POST("/contact", contactHandler.SubmitContact)
			public.GET("/projects", projectHandler.GetAll)
			public.GET("/projects/:id", projectHandler.GetByID)
		}

		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			admin.POST("/projects", projectHandler.Create)
			admin.PUT("/projects/:id", projectHandler.Update)
			admin.DELETE("/projects/:id", projectHandler.Delete)
		}
	}

	log.Printf("Server jalan di :%s\n", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("gagal jalankan server: %v", err)
	}
}
