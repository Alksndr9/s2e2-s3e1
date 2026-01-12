package app

import (
	"fmt"
	"image/color"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const (
	EmailRegex    = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	PasswordRegex = `^.{12,}$`
	FIORegex      = `[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+`
	PhoneRegex    = `^(?:\+7|8)?9(?:\d{9})$`
)

func (a *App) ShowAdminMainWindow() {
	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	usersButton := widget.NewButton("Пользователи", func() {
		window.Close()
		a.ShowAdminUsersWindow(1, "", "", nil, nil, nil, nil)
	})

	groupsButton := widget.NewButton("Группы", func() {})
	subjectButton := widget.NewButton("Предметы", func() {})
	scheduleItemButton := widget.NewButton("Расписание", func() {})

	content := container.NewBorder(
		nil, // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			usersButton,
			subjectButton,
			groupsButton,
			scheduleItemButton,
		),
	)

	window.SetContent(content)
	window.Show()
}

func (a *App) ShowAdminUsersWindow(
	order int,
	searchQuery, role string,
	createdFrom *time.Time,
	createdTo *time.Time,
	loginFrom *time.Time,
	loginTo *time.Time,
) {
	emailValidator := validation.NewRegexp(EmailRegex, "Некорректный email")
	passwordValidator := validation.NewRegexp(passwordRegex, "Некорректный пароль")
	FIOValidator := validation.NewRegexp(FIORegex, "Некорректное ФИО")
	phonevalidator := validation.NewRegexp(PhoneRegex, "Некорректный номер телефона")

	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	data, err := a.userService.GetUsersWithFilterOrdered(
		order,
		searchQuery,
		role,
		createdFrom,
		createdTo,
		loginFrom,
		loginTo,
	)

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
					switch order {
					case 2:
						label.SetText("ФИО ↓")
					case -2:
						label.SetText("ФИО ↑")
					default:
						label.SetText("ФИО")
					}
				case 3:
					switch order {
					case 3:
						label.SetText("Почта ↓")
					case -3:
						label.SetText("Почта ↑")
					default:
						label.SetText("Почта")
					}
				case 4:
					switch order {
					case 4:
						label.SetText("Номер телефона ↓")
					case -4:
						label.SetText("Номер телефона ↑")
					default:
						label.SetText("Номер телефона")
					}
				case 5:
					switch order {
					case 5:
						label.SetText("Роль ↓")
					case -5:
						label.SetText("Роль ↑")
					default:
						label.SetText("Роль")
					}
				case 6:
					switch order {
					case 6:
						label.SetText("Дата и время создания ↓")
					case -6:
						label.SetText("Дата и время создания ↑")
					default:
						label.SetText("Дата и время создания")
					}
				case 7:
					switch order {
					case 7:
						label.SetText("Время последнего входа ↓")
					case -7:
						label.SetText("Время последнего входа ↑")
					default:
						label.SetText("Время последнего входа")
					}
				case 8:
					switch order {
					case 8:
						label.SetText("Хэш пароля ↓")
					case -8:
						label.SetText("Хэш пароля ↑")
					default:
						label.SetText("Хэш пароля")
					}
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
					if user.LastLogin != nil {
						label.SetText(user.LastLogin.Format("2006-01-02 15:04:05"))
					} else {
						label.SetText("NULL")
					}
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
			case 1:
				form := dialog.NewConfirm(
					"Удаление пользователя",
					"Вы уверены что хотите удалить пользователя?",
					func(b bool) {
						if b {
							err := a.userService.DeleteUser(user.ID)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo,
							)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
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
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo,
							)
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
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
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
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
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
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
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
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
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
			case 2:
				if order == 2 {
					order = -2
				} else {
					order = 2
				}
			case 3:
				if order == 3 {
					order = -3
				} else {
					order = 3
				}
			case 4:
				if order == 4 {
					order = -4
				} else {
					order = 4
				}
			case 5:
				if order == 5 {
					order = -5
				} else {
					order = 5
				}
			case 6:
				if order == 6 {
					order = -6
				} else {
					order = 6
				}
			case 7:
				if order == 7 {
					order = -7
				} else {
					order = 7
				}
			case 8:
				if order == 8 {
					order = -8
				} else {
					order = 8
				}

			}
			window.Close()
			a.ShowAdminUsersWindow(
				order,
				searchQuery,
				role,
				createdFrom,
				createdTo,
				loginFrom,
				loginTo,
			)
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
					a.ShowAdminUsersWindow(
						order,
						searchQuery,
						role,
						createdFrom,
						createdTo,
						loginFrom,
						loginTo)
				}
			},
			window,
		)

		newUsersDialog := dialog.NewCustom(
			"Создание новых пользователей",
			"❌",
			&widget.Menu{Items: []fyne.CanvasObject{
				widget.NewButton("Создать одного пользователя", func() {
					form.Show()
				}),
				widget.NewButton("Импорт данных пользователей", func() {
					dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
						if err != nil || reader == nil {
							return
						}
						defer reader.Close()

						data, err := os.ReadFile(reader.URI().Path())
						if err != nil {
							dialog.ShowError(err, window)
							return
						}

						if err := a.userService.ParseUsersFromJSON(string(data)); err != nil {
							dialog.ShowError(err, window)
						} else {
							dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
							window.Close()

							a.ShowAdminUsersWindow(
								order,
								"",
								"",
								nil,
								nil,
								nil,
								nil,
							)
						}

					}, window)

				}),
				widget.NewButton("Экспорт данных пользователей", func() {}),
			},
			},
			window,
		)

		newUsersDialog.Show()
		form.Resize(fyne.NewSize(500, 300))
	})
	button.Importance = widget.HighImportance

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Поиск")

	filterRoleEntry := widget.NewSelectEntry([]string{"Админ", "Студент", "Преподаватель"})
	filterRoleEntry.SetPlaceHolder("Роль")

	filterCreateText := canvas.NewText("\t\tСоздан", color.Black)
	filterLeftCreateEntry := widget.NewDateEntry()
	filterLeftCreateEntry.SetPlaceHolder("c")
	filterRightCreateEntry := widget.NewDateEntry()
	filterRightCreateEntry.SetPlaceHolder("по")

	filterLoginText := canvas.NewText("\t\tОнлайн", color.Black)
	filterLeftLoginEntry := widget.NewDateEntry()
	filterLeftLoginEntry.SetPlaceHolder("c")
	filterRightLoginEntry := widget.NewDateEntry()
	filterRightLoginEntry.SetPlaceHolder("по")

	searchButton := widget.NewButton("🔍", func() {
		searchText := searchEntry.Text
		roleText := filterRoleEntry.Text
		filterCreatedFrom := filterLeftCreateEntry.Date
		filterCreatedTo := filterRightCreateEntry.Date
		filterLoginFrom := filterLeftLoginEntry.Date
		filterLoginTo := filterRightLoginEntry.Date

		window.Close()

		a.ShowAdminUsersWindow(
			order,
			searchText,
			roleText,
			filterCreatedFrom,
			filterCreatedTo,
			filterLoginFrom,
			filterLoginTo,
		)
	})
	searchButton.Importance = widget.SuccessImportance

	noFilterButton := widget.NewButton("❌", func() {
		window.Close()
		a.ShowAdminUsersWindow(
			order,
			"",
			"",
			nil,
			nil,
			nil,
			nil,
		)
	})
	searchButton.Importance = widget.LowImportance

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			button,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				searchButton,
				noFilterButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
				searchEntry,
				filterRoleEntry,
				filterCreateText, filterLeftCreateEntry, filterRightCreateEntry,
				filterLoginText, filterLeftLoginEntry, filterRightLoginEntry,
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		list,
	)

	window.SetContent(content)
	window.Show()
}
