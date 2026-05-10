package main

import (
	"log"

	"job-portal/config"
	"job-portal/migrate"
	"job-portal/routers"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	utils.InitDB()
	utils.InitRedis()

	if err := migrate.AutoMigrate(); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	if err := migrate.Seed(); err != nil {
		log.Printf("Warning: Failed to seed data: %v", err)
	}

	r := gin.Default()
	routers.SetupRoutes(r)

	log.Printf("Server starting on port %s", config.GlobalConfig.Server.Port)
	if err := r.Run(":" + config.GlobalConfig.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
