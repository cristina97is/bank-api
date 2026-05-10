package main

import (
	"database/sql"
	"net/http"

	"bank-api-go/internal/config"
	"bank-api-go/internal/handler"
	"bank-api-go/internal/repository"
	"bank-api-go/internal/router"
	"bank-api-go/internal/scheduler"
	"bank-api-go/internal/service"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()
	log := logrus.New()
	level, _ := logrus.ParseLevel(cfg.LogLevel)
	log.SetLevel(level)

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	repo := repository.New(db)
	svc := service.New(repo, cfg, log)
	h := handler.New(svc)
	r := router.New(h, svc.JWTSecret())
	cron := scheduler.Start(svc, log)
	defer cron.Stop()

	log.Infof("bank API started on :%s", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, r); err != nil {
		log.Fatal(err)
	}
}
