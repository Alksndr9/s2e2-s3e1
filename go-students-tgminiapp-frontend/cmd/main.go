package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"s2e2-s3e1/go-students-tgminiapp-frontend/app"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/config"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/groups"
	scheduleitem "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/schedule_item"
	subjects "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/subjetcs"
	repository "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/user"
	groups_service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/groups"
	scheduleitem_service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/schedule_item"
	subjects_service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/subjetcs"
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
	groupsRepo := groups.NewRepo(db)
	subjectRepo := subjects.NewRepo(db)
	scheduleItemRepo := scheduleitem.NewRepo(db)

	userService := service.NeUserService(userRepo, logger)
	GroupsService := groups_service.NewUserService(groupsRepo, logger)
	subjectService := subjects_service.NewUserService(subjectRepo, logger)
	scheduleItemService := scheduleitem_service.NewScheduleItemService(scheduleItemRepo, logger)

	app := app.NewApp(userService, GroupsService, subjectService, scheduleItemService)
	app.ShowWelcomeWindow()
	app.FyneApp.Run()
}
