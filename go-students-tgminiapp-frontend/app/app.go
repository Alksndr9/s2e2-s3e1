package app

import (
	service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/user"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

type App struct {
	userService *service.UserService
	FyneApp     fyne.App
}

func NewApp(service *service.UserService) *App {
	return &App{
		userService: service,
		FyneApp:     app.NewWithID("com.schedule.studentmanager"),
	}
}
