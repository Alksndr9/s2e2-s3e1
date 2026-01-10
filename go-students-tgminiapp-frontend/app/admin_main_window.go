package app

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

var order = 1

const (
	EmailRegex    = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	PasswordRegex = `^.{12,}$`
	FIORegex      = `[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+`
	PhoneRegex    = `^(?:\+7|8)?9(?:\d{9})$`
)

func (a *App) ShowAdminMainWindow() {
	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1900, 1000))

	button := widget.NewButton("Пользователи", func() {
		window.Close()
		a.ShowAdminUsersWindow()
	})

	content := container.NewBorder(
		nil,    // Верхний элемент
		button, // Нижний элемент
		nil,    // Левый элемент
		nil,    // Правый элемент
	)

	window.SetContent(content)
	window.Show()
}

func (a *App) ShowAdminUsersWindow() {
	emailValidator := validation.NewRegexp(EmailRegex, "Некорректный email")
	passwordValidator := validation.NewRegexp(passwordRegex, "Некорректный пароль")
	FIOValidator := validation.NewRegexp(FIORegex, "Некорректное ФИО")
	phonevalidator := validation.NewRegexp(PhoneRegex, "Некорректный номер телефона")

	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1900, 1000))

	data, err := a.userService.GetUsersOrderBy(order)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(order)

	list := widget.NewTable(
		func() (int, int) {
			return len(data) + 1, 9
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("wide content")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle = fyne.TextStyle{Bold: true}
				switch i.Col {
				case 0:
					label.SetText("")
				case 1:
					switch order {
					case 1:
						label.SetText("ID ↓")
					case -1:
						label.SetText("ID ↑")
					default:
						label.SetText("ID")
					}
				case 2:
					label.SetText("ФИО")
				case 3:
					label.SetText("Почта")
				case 4:
					label.SetText("Номер телефона")
				case 5:
					label.SetText("Роль")
				case 6:
					label.SetText("Дата и время создания")
				case 7:
					label.SetText("Время последнего входа")
				case 8:
					label.SetText("Хэш пароля")
				}

			} else {
				user := data[i.Row-1]

				switch i.Col {
				case 0:
					label.SetText(fmt.Sprint(i.Row))
				case 1:
					label.SetText(fmt.Sprint(user.ID))
				case 2:
					label.SetText(user.Username)
				case 3:
					label.SetText(user.Email)
				case 4:
					label.SetText(user.PhoneNumber)
				case 5:
					label.SetText(user.Role)
				case 6:
					label.SetText(user.CreatedAt.Format("2006-01-02 15:04:05"))
				case 7:
					label.SetText(user.CreatedAt.Format("2006-01-02 15:04:05"))
				case 8:
					label.SetText(user.PasswordHash)
				}
			}

		})

	list.OnSelected = func(id widget.TableCellID) {
		if id.Row != 0 {
			user, err := a.userService.GetUserByID(data[id.Row-1].ID)
			if err != nil {
				return
			}

			fioUpdateEntry := widget.NewEntry()
			fioUpdateEntry.Validator = FIOValidator

			emailUpdateEntry := widget.NewEntry()
			emailUpdateEntry.Validator = emailValidator

			passwordUpdateEntry := widget.NewPasswordEntry()
			passwordUpdateEntry.Validator = passwordValidator

			phoneUpdateEntry := widget.NewEntry()
			phoneUpdateEntry.Validator = phonevalidator

			roleUpdateEntry := widget.NewSelectEntry([]string{"Студент", "Преподаватель"})

			switch id.Col {
			case 2:
				form := dialog.NewForm(
					"Редактирование ФИО пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новое ФИО", fioUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Username = fioUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow()
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 3:
				form := dialog.NewForm(
					"Редактирование почты пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый email", emailUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Email = emailUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow()
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 4:
				form := dialog.NewForm(
					"Редактирование номера телефона пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый номер телефона", phoneUpdateEntry),
					},
					func(b bool) {
						if b {
							user.PhoneNumber = phoneUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow()
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 5:
				form := dialog.NewForm(
					"Редактирование номера телефона пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новая роль пользователя", roleUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Role = roleUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow()
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 8:
				form := dialog.NewForm(
					"Редактирование пароля пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый пароль пользователя", passwordUpdateEntry),
					},
					func(b bool) {
						if b {
							user.PasswordHash = passwordUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow()
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			}
		} else {
			switch id.Col {
			case 1:
				if order == 1 {
					order = -1
				} else {
					order = 1
				}
			}
			window.Close()
			a.ShowAdminUsersWindow()
		}
	}

	list.SetColumnWidth(0, 50)
	list.SetColumnWidth(2, 300)
	list.SetColumnWidth(3, 200)
	list.SetColumnWidth(4, 150)
	list.SetColumnWidth(6, 200)
	list.SetColumnWidth(7, 200)

	button := widget.NewButton("+", func() {
		FIOEntry := widget.NewEntry()
		FIOEntry.Validator = FIOValidator

		emailEntry := widget.NewEntry()
		emailEntry.Validator = emailValidator

		passwordEntry := widget.NewPasswordEntry()
		passwordEntry.Validator = passwordValidator

		phoneEntry := widget.NewEntry()
		phoneEntry.Validator = phonevalidator

		roleEntry := widget.NewSelectEntry([]string{"Студент", "Преподаватель"})

		form := dialog.NewForm(
			"Создание нового пользователя",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("ФИО", FIOEntry),
				widget.NewFormItem("Почта", emailEntry),
				widget.NewFormItem("Пароль", passwordEntry),
				widget.NewFormItem("Номер телефона", phoneEntry),
				widget.NewFormItem("Роль", roleEntry),
			},
			func(b bool) {
				if b {
					err := a.userService.CreateUser(
						FIOEntry.Text,
						passwordEntry.Text,
						emailEntry.Text,
						phoneEntry.Text,
						roleEntry.Text,
					)
					if err != nil {
						return
					}
					window.Close()
					a.ShowAdminUsersWindow()
				}
			},
			window,
		)

		form.Show()
		form.Resize(fyne.NewSize(500, 300))
	})
	button.Importance = widget.HighImportance

	content := container.NewBorder(
		nil,    // Верхний элемент
		button, // Нижний элемент
		nil,    // Левый элемент
		nil,    // Правый элемент
		list,
	)

	window.SetContent(content)
	window.Show()
}
