package app

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const (
	emailRegex    = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	passwordRegex = `^.{12,}$`
)

func (a *App) ShowWelcomeWindow() {
	welcomeWindow := a.FyneApp.NewWindow("Расписание")
	welcomeWindow.Resize(fyne.NewSize(400, 200))
	emailValidator := validation.NewRegexp(emailRegex, "Некорректный email")
	passwordValidator := validation.NewRegexp(passwordRegex, "Некорректный пароль")

	emailEntry := widget.NewEntry()
	emailEntry.SetPlaceHolder("Почта")
	emailEntry.Validator = emailValidator

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.Validator = passwordValidator
	passwordEntry.SetPlaceHolder("Пароль")

	statusLabel := widget.NewLabel("")
	var role string

	loginButton := widget.NewButton("Войти", func() {
		email := emailEntry.Text
		password := passwordEntry.Text
		resp, err := a.userService.Login(email, password)
		if err != nil {
			statusLabel.SetText("❌" + err.Error())
			return
		}
		fmt.Println(resp)

		// Устанавливаем текущего пользователя
		a.SetCurrentUser(resp)

		role = resp.Role

		welcomeWindow.Close()

		switch role {
		case "student":
			a.ShowStudentMainWindow()
		case "teacher":
			a.ShowTeacherMainWindow()
		case "admin":
			a.ShowAdminMainWindow()
		}
	})
	loginButton.Importance = widget.HighImportance

	welcomeWindow.SetContent(
		container.New(
			layout.NewVBoxLayout(),
			emailEntry,
			passwordEntry,
			loginButton,
			statusLabel,
		),
	)
	welcomeWindow.Show()
}
