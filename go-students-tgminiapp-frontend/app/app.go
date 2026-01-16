package app

import (
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	groups "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/groups"
	scheduleitem_service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/schedule_item"
	subjects_service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/subjetcs"
	service "s2e2-s3e1/go-students-tgminiapp-frontend/internal/service/user"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

type App struct {
	userService         *service.UserService
	groupsService       *groups.GroupsService
	subjectService      *subjects_service.SubjectsService
	scheduleItemService *scheduleitem_service.ScheduleItemService
	FyneApp             fyne.App
	currentUser         *domain.User
}

func (a *App) SetCurrentUser(user *domain.User) {
	a.currentUser = user
}

func (a *App) GetCurrentUser() *domain.User {
	return a.currentUser
}

func NewApp(user *service.UserService, groups *groups.GroupsService, subject *subjects_service.SubjectsService, scheduleItem *scheduleitem_service.ScheduleItemService) *App {
	return &App{
		userService:         user,
		subjectService:      subject,
		groupsService:       groups,
		scheduleItemService: scheduleItem,
		FyneApp:             app.NewWithID("com.schedule.studentmanager"),
	}
}
