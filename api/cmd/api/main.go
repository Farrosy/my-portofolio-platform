package main

import (
	"log"

	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/Farrosy/portfolio-platform/api/internal/config"
	apihttp "github.com/Farrosy/portfolio-platform/api/internal/delivery/http"
	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	apiqueue "github.com/Farrosy/portfolio-platform/api/internal/queue"
	repomysql "github.com/Farrosy/portfolio-platform/api/internal/repository/mysql"
	"github.com/Farrosy/portfolio-platform/api/internal/usecase"
)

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

	// Wiring Contact module (sudah ada sebelumnya)
	publisher := apiqueue.NewRedisPublisher("localhost:6379")
	contactHandler := apihttp.NewContactHandler(publisher)

	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		public := v1.Group("/public")
		{
			public.POST("/contact", contactHandler.SubmitContact)
			public.GET("/projects", projectHandler.GetAll)
			public.GET("/projects/:id", projectHandler.GetByID)
		}

		admin := v1.Group("/admin")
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
