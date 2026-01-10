package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"s2e2-s3e1/go-students-tgminiapp-frontend/app"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/config"
	repository "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/user"
	service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/user"
	"s2e2-s3e1/go-students-tgminiapp-frontend/pkg/logger"
	"s2e2-s3e1/go-students-tgminiapp-frontend/pkg/psql"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatalf("Config error %w", err)
	}
	logger := logger.InitLogger(cfg.Env)
	fmt.Println(cfg)

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := psql.Connect(rootCtx, cfg, logger)
	if err != nil {
		logger.Error("failed to init db", zap.Error(err))
		os.Exit(1)
	}
	logger.Info("successfully connected to the db")

	userRepo := repository.NewRepo(db)
	userService := service.NeUserService(userRepo, logger)

	app := app.NewApp(userService)
	app.ShowWelcomeWindow()
	app.FyneApp.Run()
}
