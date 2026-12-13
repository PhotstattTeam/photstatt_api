package main

import (
	"log"

	_ "consiliumous-backend/docs" // swagger 生成的文档（swag init）

	"consiliumous-backend/internal/config"
	"consiliumous-backend/internal/database"
	"consiliumous-backend/internal/handler"
	"consiliumous-backend/internal/router"
	"consiliumous-backend/internal/service"
)

//	@title			ConsiliumOus / photstatt API
//	@version		1.0
//	@description	后端 REST API（Go + Gin + GORM），支持用户认证、项目/Issue/计划/个人计划等。
//	@host			localhost:8081
//	@BasePath		/api
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("建表失败: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("执行迁移失败: %v", err)
	}
	if err := database.SeedSystemAdmin(db, cfg.SystemAdminEmail, cfg.SystemAdminPassword); err != nil {
		log.Fatalf("初始化系统管理员失败: %v", err)
	}
	if cfg.SeedDemo {
		if err := database.SeedDemoData(db); err != nil {
			log.Fatalf("写入演示数据失败: %v", err)
		}
	}

	authSvc := service.NewAuthService(db, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	projSvc := service.NewProjectService(db)
	subSvc := service.NewSubProjectService(db)
	issueSvc := service.NewIssueService(db)
	planSvc := service.NewPlanService(db)
	taskSvc := service.NewTaskService(db)
	personalSvc := service.NewPersonalPlanService(db)
	syncSvc := service.NewSyncService(db)
	prefsSvc := service.NewPreferenceService(db)
	h := handler.NewHandler(authSvc, projSvc, subSvc, issueSvc, planSvc, taskSvc, personalSvc, syncSvc, prefsSvc)

	r := router.New(h, cfg)
	log.Printf("ConsiliumOus 后端启动，监听 :%s（数据库: %s）", cfg.Port, cfg.DBDriver)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
