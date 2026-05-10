package routers

import (
	"job-portal/handlers"
	"job-portal/middleware"
	"job-portal/models"
	"job-portal/repositories"
	"job-portal/services"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	db := utils.GetDB()
	redisClient := utils.GetRedis()

	userRepo := repositories.NewUserRepository(db)
	companyRepo := repositories.NewCompanyRepository(db)
	applicantRepo := repositories.NewApplicantRepository(db)
	jobRepo := repositories.NewJobRepository(db)
	applicationRepo := repositories.NewApplicationRepository(db)

	authService := services.NewAuthService(userRepo, companyRepo, applicantRepo)
	companyService := services.NewCompanyService(companyRepo, jobRepo, applicationRepo)
	applicantService := services.NewApplicantService(applicantRepo, jobRepo, applicationRepo)
	jobService := services.NewJobService(jobRepo, redisClient)

	authHandler := handlers.NewAuthHandler(authService)
	companyHandler := handlers.NewCompanyHandler(companyService)
	applicantHandler := handlers.NewApplicantHandler(applicantService)
	jobHandler := handlers.NewJobHandler(jobService)

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register/company", authHandler.RegisterCompany)
			auth.POST("/register/applicant", authHandler.RegisterApplicant)
			auth.POST("/login", authHandler.Login)
		}

		public := api.Group("/public")
		{
			public.GET("/jobs/hot", jobHandler.GetHotJobs)
		}

		company := api.Group("/company")
		company.Use(middleware.AuthMiddleware(string(models.RoleCompany)))
		{
			company.POST("/jobs", companyHandler.CreateJob)
			company.PUT("/jobs/:id", companyHandler.UpdateJob)
			company.PATCH("/jobs/:id/deactivate", companyHandler.DeactivateJob)
			company.GET("/jobs/:id/applications", companyHandler.GetApplicationsByJobID)
			company.PUT("/applications/:id/status", companyHandler.UpdateApplicationStatus)
		}

		applicant := api.Group("/applicant")
		applicant.Use(middleware.AuthMiddleware(string(models.RoleApplicant)))
		{
			applicant.GET("/jobs/search", applicantHandler.SearchJobs)
			applicant.POST("/jobs/:id/favorite", applicantHandler.AddFavorite)
			applicant.DELETE("/jobs/:id/favorite", applicantHandler.RemoveFavorite)
			applicant.GET("/favorites", applicantHandler.GetFavorites)
			
			apply := applicant.Group("")
			apply.Use(middleware.RateLimitMiddleware())
			{
				apply.POST("/jobs/:id/apply", applicantHandler.ApplyForJob)
			}
			
			applicant.GET("/applications", applicantHandler.GetMyApplications)
		}
	}
}
