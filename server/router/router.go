package router

import (
	"zest-server/config"
	"zest-server/database"
	"zest-server/handler"
	"zest-server/middleware"
	"zest-server/repository"
	"zest-server/service"

	"github.com/gin-gonic/gin"
)

type Services struct {
	Job *service.JobService
}

func Setup(cfg *config.Config) (*gin.Engine, *Services) {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	middleware.InitJWT(&cfg.JWT)

	r := gin.New()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS())
	r.Use(gin.Recovery())

	db := database.DB

	userRepo := repository.NewUserRepo(db)
	authSvc := service.NewAuthService(userRepo, &cfg.JWT)
	authH := handler.NewAuthHandler(authSvc)

	caseRepo := repository.NewCaseRepo(db)
	caseSvc := service.NewCaseService(caseRepo)
	caseH := handler.NewCaseHandler(caseSvc)

	jobRepo := repository.NewJobRepo(db)
	jobSvc := service.NewJobService(jobRepo, caseRepo)
	jobH := handler.NewJobHandler(jobSvc)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		cases := api.Group("/cases")
		cases.Use(middleware.AuthRequired())
		{
			cases.GET("", caseH.List)
			cases.GET("/:id", caseH.Get)
			cases.POST("", caseH.Create)
			cases.PUT("/:id", caseH.Update)
			cases.DELETE("/:id", caseH.Delete)
		}

		jobs := api.Group("/jobs")
		jobs.Use(middleware.AuthRequired())
		{
			jobs.GET("", jobH.List)
			jobs.POST("/run", jobH.Run)
			jobs.GET("/:id", jobH.Status)
		}
	}

	return r, &Services{Job: jobSvc}
}
