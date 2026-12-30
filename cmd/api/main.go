package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/config"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/handler"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if cfg.ServerAddr == "" || cfg.DBDSN == "" {
		log.Fatal("配置不完整: server_addr 和 db_dsn 都必须填写")
	}
	if cfg.JWTSecret == "" || cfg.JWTExpireHours <= 0 {
		log.Fatal("配置不完整: jwt_secret 和 jwt_expire_hours 必须填写")
	}

	db, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("连接 MySQL 失败：%v", err)
	}

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(
		userRepo,
		cfg.JWTSecret,
		time.Duration(cfg.JWTExpireHours)*time.Hour,
	)

	appRepo := repository.NewApplicationRepository(db)
	appSvc := service.NewApplicationService(appRepo)

	eventRepo := repository.NewEventRepository(db)
	eventSvc := service.NewEventService(appRepo, eventRepo)

	r := handler.NewRouter(handler.RouterDeps{
		Auth:         authSvc,
		Applications: appSvc,
		Events:       eventSvc,
	})

	addr := cfg.ServerAddr
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("API listen on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}

}
