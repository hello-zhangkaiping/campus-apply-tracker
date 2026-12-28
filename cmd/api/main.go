package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatal("加载配置失败：%v", err)
	}
	if cfg.ServerAddr == "" || cfg.DBDSN == "" {
		log.Fatal("配置不完整：server_addr 和 db_dsn 都必须填写")
	}

	db, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("连接 MySQL 失败：%v", err)
	}

	addr := cfg.ServerAddr
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("API listen on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}

}
