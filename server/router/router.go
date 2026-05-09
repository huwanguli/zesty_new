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
	Job       *service.JobService
	Scheduler *service.Scheduler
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
	importSvc := service.NewImportService(caseSvc)
	jobRepo := repository.NewJobRepo(db)
	caseH := handler.NewCaseHandler(caseSvc, importSvc, jobRepo)

	suiteRepo := repository.NewSuiteRepo(db)
	suiteSvc := service.NewSuiteService(suiteRepo, caseRepo)
	suiteH := handler.NewSuiteHandler(suiteSvc, jobRepo)

	reportSvc := service.NewReportService(jobRepo, "reports", "")
	jobSvc := service.NewJobService(jobRepo, caseRepo, suiteRepo, reportSvc)
	jobH := handler.NewJobHandler(jobSvc, reportSvc)

	schedRepo := repository.NewScheduleRepo(db)
	scheduler := service.NewScheduler(schedRepo, jobSvc)
	schedSvc := service.NewScheduleService(schedRepo, scheduler)
	schedH := handler.NewScheduleHandler(schedSvc, jobRepo)
	dashH := handler.NewDashboardHandler(jobRepo)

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
			cases.POST("/import", caseH.Import)
			cases.PUT("/:id", caseH.Update)
			cases.DELETE("/:id", caseH.Delete)
		}

		suites := api.Group("/suites")
		suites.Use(middleware.AuthRequired())
		{
			suites.GET("", suiteH.List)
			suites.GET("/:id", suiteH.Get)
			suites.POST("", suiteH.Create)
			suites.PUT("/:id", suiteH.Update)
			suites.DELETE("/:id", suiteH.Delete)
			suites.POST("/:id/cases", suiteH.AddCase)
			suites.DELETE("/:id/cases/:caseId", suiteH.RemoveCase)
		}

		jobs := api.Group("/jobs")
		jobs.Use(middleware.AuthRequired())
		{
			jobs.GET("", jobH.List)
			jobs.POST("/run", jobH.Run)
			jobs.GET("/:id", jobH.Status)
		}

		// Report is public — opens in new browser tab without token
		api.GET("/jobs/:id/report", jobH.Report)

		schedules := api.Group("/schedules")
		schedules.Use(middleware.AuthRequired())
		{
			schedules.GET("", schedH.List)
			schedules.POST("", schedH.Create)
			schedules.PUT("/:id", schedH.Update)
			schedules.DELETE("/:id", schedH.Delete)
		}

		dash := api.Group("/dashboard")
		dash.Use(middleware.AuthRequired())
		{
			dash.GET("/stats", dashH.Stats)
		}
	}

	return r, &Services{Job: jobSvc, Scheduler: scheduler}
}
